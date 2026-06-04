package repo

import (
	"context"
	"strings"

	"openimis-custom/backend/internal/db"
	"openimis-custom/backend/internal/models"
)

// LookupRepo serves the typeahead pickers on the claim form.
type LookupRepo struct{ DB *db.DB }

func (r *LookupRepo) Items(ctx context.Context, q string, limit int) ([]models.Lookup, error) {
	return r.lookup(ctx, q, limit,
		`"tblItems"`, `"ItemID"`, `"ItemCode"`, `"ItemName"`, `"ItemPrice"`)
}

func (r *LookupRepo) Services(ctx context.Context, q string, limit int) ([]models.Lookup, error) {
	return r.lookup(ctx, q, limit,
		`"tblServices"`, `"ServiceID"`, `"ServiceCode"`, `"ServiceName"`, `"ServicePrice"`)
}

func (r *LookupRepo) Diagnoses(ctx context.Context, q string, limit int) ([]models.Lookup, error) {
	return r.lookup(ctx, q, limit,
		`"tblICDCodes"`, `"ICDID"`, `"ICDCode"`, `"ICDName"`, ``)
}

func (r *LookupRepo) ClaimAdmins(ctx context.Context, q string, limit int) ([]models.Lookup, error) {
	return r.lookup(ctx, q, limit,
		`"tblClaimAdmin"`, `"ClaimAdminID"`, `"Code"`,
		`COALESCE("LastName",'') || ' ' || COALESCE("OtherNames",'')`, ``)
}

func (r *LookupRepo) HealthFacilities(ctx context.Context, q string, limit int) ([]models.Lookup, error) {
	return r.lookup(ctx, q, limit,
		`"tblHF"`, `"HfID"`, `"HFCode"`, `"HFName"`, ``)
}

// lookup runs a uniform list query against any (table, id, code, name, price?) shape.
// codeExpr and nameExpr can be column names or SQL expressions (e.g. concat).
// priceExpr is empty for tables without a price column.
func (r *LookupRepo) lookup(ctx context.Context, q string, limit int,
	table, idExpr, codeExpr, nameExpr, priceExpr string) ([]models.Lookup, error) {

	if limit < 1 || limit > 100 {
		limit = 25
	}
	like := likeOp(r.DB)

	where := []string{`"ValidityTo" IS NULL`}
	var args []any
	if s := strings.TrimSpace(q); s != "" {
		s = "%" + s + "%"
		where = append(where, `(`+codeExpr+` `+like+` ? OR `+nameExpr+` `+like+` ?)`)
		args = append(args, s, s)
	}
	cols := idExpr + `, ` + codeExpr + `, ` + nameExpr
	if priceExpr != "" {
		cols += `, ` + priceExpr
	}
	// Concat in MSSQL — only matters for the claim-admin lookup that uses ||.
	if r.DB.Driver == db.MSSQL {
		cols = strings.ReplaceAll(cols, `||`, `+`)
	}
	sql := `SELECT ` + cols + ` FROM ` + table +
		` WHERE ` + strings.Join(where, " AND ") +
		` ORDER BY ` + codeExpr
	sql = r.DB.Rebind(r.DB.Paginate(sql, limit, 0))

	rows, err := r.DB.QueryContext(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Lookup{}
	for rows.Next() {
		var it models.Lookup
		if priceExpr != "" {
			if err := rows.Scan(&it.ID, &it.Code, &it.Name, &it.Price); err != nil {
				return nil, err
			}
		} else {
			if err := rows.Scan(&it.ID, &it.Code, &it.Name); err != nil {
				return nil, err
			}
		}
		out = append(out, it)
	}
	return out, rows.Err()
}
