package repo

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"openimis-custom/backend/internal/db"
	"openimis-custom/backend/internal/middleware"
	"openimis-custom/backend/internal/models"
)

type InsureeRepo struct{ DB *db.DB }

const insureeColumns = `"InsureeID", "CHFID", COALESCE("LastName",''), COALESCE("OtherNames",''),
                        "DOB", COALESCE("Gender",''), COALESCE("Phone",''), COALESCE("Email",''),
                        COALESCE("IsHead", false), "FamilyID"`

func scanInsuree(s interface {
	Scan(dest ...any) error
}) (models.Insuree, error) {
	var it models.Insuree
	var gender string
	err := s.Scan(&it.InsureeID, &it.CHFID, &it.LastName, &it.OtherNames,
		&it.DOB, &gender, &it.Phone, &it.Email, &it.IsHead, &it.FamilyID)
	it.Gender = strings.TrimSpace(gender)
	return it, err
}

// List with optional filters: q, gender (M|F), isHead (true|false).
func (r *InsureeRepo) List(ctx context.Context, p middleware.PageParams) (*models.Page[models.Insuree], error) {
	where := []string{`"ValidityTo" IS NULL`}
	var args []any
	like := likeOp(r.DB)

	if p.Search != "" {
		where = append(where, `("CHFID" `+like+` ? OR "LastName" `+like+` ? OR "OtherNames" `+like+` ?)`)
		s := "%" + p.Search + "%"
		args = append(args, s, s, s)
	}
	if g := strings.ToUpper(strings.TrimSpace(p.Query.Get("gender"))); g == "M" || g == "F" {
		where = append(where, `"Gender" = ?`)
		args = append(args, g)
	}
	switch strings.ToLower(p.Query.Get("isHead")) {
	case "true", "1", "yes":
		where = append(where, `"IsHead" = ?`)
		args = append(args, true)
	case "false", "0", "no":
		where = append(where, `"IsHead" = ?`)
		args = append(args, false)
	}

	whereSQL := strings.Join(where, " AND ")

	var total int
	countQ := r.DB.Rebind(`SELECT COUNT(*) FROM "tblInsuree" WHERE ` + whereSQL)
	if err := r.DB.QueryRowContext(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, err
	}

	listQ := `SELECT ` + insureeColumns + `
	          FROM "tblInsuree" WHERE ` + whereSQL + `
	          ORDER BY "InsureeID" DESC`
	listQ = r.DB.Rebind(r.DB.Paginate(listQ, p.PageSize, p.Offset))

	rows, err := r.DB.QueryContext(ctx, listQ, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []models.Insuree{}
	for rows.Next() {
		it, err := scanInsuree(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	totalPages := (total + p.PageSize - 1) / p.PageSize
	return &models.Page[models.Insuree]{
		Items: items, Total: total, Page: p.Page, PageSize: p.PageSize, TotalPages: totalPages,
	}, rows.Err()
}

func (r *InsureeRepo) GetByID(ctx context.Context, id int64) (*models.Insuree, error) {
	q := r.DB.Rebind(`SELECT ` + insureeColumns + `
	                  FROM "tblInsuree"
	                  WHERE "InsureeID" = ? AND "ValidityTo" IS NULL`)
	row := r.DB.QueryRowContext(ctx, q, id)
	it, err := scanInsuree(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &it, nil
}

func likeOp(d *db.DB) string {
	if d.Driver == db.Postgres {
		return "ILIKE"
	}
	return "LIKE"
}
