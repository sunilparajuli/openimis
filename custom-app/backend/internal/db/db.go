// Package db provides a small dialect-aware wrapper around database/sql so the
// same repository code works against Postgres (now) and MSSQL (later).
//
// We deliberately avoid an ORM. All queries are raw SQL written with `?`
// placeholders; the dialect rebinds them to $1/$2... for Postgres or @p1/@p2...
// for MSSQL. Pagination is also dialect-specific (LIMIT/OFFSET vs
// OFFSET..FETCH NEXT).
package db

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/microsoft/go-mssqldb"
)

type Driver string

const (
	Postgres Driver = "postgres"
	MSSQL    Driver = "mssql"
)

type DB struct {
	*sql.DB
	Driver Driver
}

func Open(driver, dsn string) (*DB, error) {
	var sqlDriver string
	switch Driver(driver) {
	case Postgres:
		sqlDriver = "pgx"
	case MSSQL:
		sqlDriver = "sqlserver"
	default:
		return nil, fmt.Errorf("unsupported DB_DRIVER: %s", driver)
	}

	sdb, err := sql.Open(sqlDriver, dsn)
	if err != nil {
		return nil, err
	}
	sdb.SetMaxOpenConns(25)
	sdb.SetMaxIdleConns(5)
	sdb.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sdb.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping %s: %w", driver, err)
	}
	return &DB{DB: sdb, Driver: Driver(driver)}, nil
}

// Rebind converts `?` placeholders into the dialect's native form.
// Identical to sqlx.Rebind but kept inline to avoid the dependency.
func (d *DB) Rebind(q string) string {
	switch d.Driver {
	case Postgres:
		return rebindNumbered(q, "$")
	case MSSQL:
		return rebindNumbered(q, "@p")
	}
	return q
}

func rebindNumbered(q, prefix string) string {
	var b strings.Builder
	b.Grow(len(q))
	n := 0
	for i := 0; i < len(q); i++ {
		if q[i] == '?' {
			n++
			b.WriteString(prefix)
			b.WriteString(strconv.Itoa(n))
		} else {
			b.WriteByte(q[i])
		}
	}
	return b.String()
}

// Paginate appends a dialect-correct OFFSET/LIMIT clause.
// IMPORTANT: the query MUST already contain an ORDER BY (MSSQL requires it).
func (d *DB) Paginate(q string, limit, offset int) string {
	switch d.Driver {
	case Postgres:
		return fmt.Sprintf("%s LIMIT %d OFFSET %d", q, limit, offset)
	case MSSQL:
		return fmt.Sprintf("%s OFFSET %d ROWS FETCH NEXT %d ROWS ONLY", q, offset, limit)
	}
	return q
}

// Quote returns a quoted identifier. openIMIS uses CamelCase column/table
// names; Postgres needs double quotes to preserve case, MSSQL uses brackets.
func (d *DB) Quote(ident string) string {
	switch d.Driver {
	case Postgres:
		return `"` + ident + `"`
	case MSSQL:
		return "[" + ident + "]"
	}
	return ident
}
