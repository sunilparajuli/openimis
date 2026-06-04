package repo

import (
	"context"
	"database/sql"
	"errors"

	"openimis-custom/backend/internal/db"
	"openimis-custom/backend/internal/models"
)

var ErrNotFound = errors.New("not found")

type UserRepo struct{ DB *db.DB }

// FindByLogin loads an active openIMIS user by LoginName.
// openIMIS uses ValidityTo IS NULL to mean "current row" (audit trail pattern).
func (r *UserRepo) FindByLogin(ctx context.Context, login string) (*models.User, string, error) {
	q := r.DB.Rebind(`
		SELECT "UserID", "LoginName", COALESCE("LastName",''), COALESCE("OtherNames",''), "StoredPassword"
		FROM "tblUsers"
		WHERE "LoginName" = ? AND "ValidityTo" IS NULL`)

	var u models.User
	var pass sql.NullString
	err := r.DB.QueryRowContext(ctx, q, login).
		Scan(&u.UserID, &u.LoginName, &u.LastName, &u.OtherNames, &pass)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	return &u, pass.String, nil
}

func (r *UserRepo) GetByID(ctx context.Context, id int64) (*models.User, error) {
	q := r.DB.Rebind(`
		SELECT "UserID", "LoginName", COALESCE("LastName",''), COALESCE("OtherNames",'')
		FROM "tblUsers"
		WHERE "UserID" = ? AND "ValidityTo" IS NULL`)
	var u models.User
	err := r.DB.QueryRowContext(ctx, q, id).
		Scan(&u.UserID, &u.LoginName, &u.LastName, &u.OtherNames)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

// LoadRolesAndRights populates u.Roles and u.Rights from tblUserRole / tblRoleRight.
func (r *UserRepo) LoadRolesAndRights(ctx context.Context, u *models.User) error {
	rolesQ := r.DB.Rebind(`
		SELECT r."RoleName"
		FROM "tblUserRole" ur
		JOIN "tblRoles" r ON r."RoleID" = ur."RoleID"
		WHERE ur."UserID" = ? AND ur."ValidityTo" IS NULL AND r."ValidityTo" IS NULL`)
	rows, err := r.DB.QueryContext(ctx, rolesQ, u.UserID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return err
		}
		u.Roles = append(u.Roles, name)
	}
	rows.Close()

	rightsQ := r.DB.Rebind(`
		SELECT DISTINCT rr."RightID"
		FROM "tblUserRole" ur
		JOIN "tblRoleRight" rr ON rr."RoleID" = ur."RoleID"
		WHERE ur."UserID" = ?
		  AND ur."ValidityTo" IS NULL AND rr."ValidityTo" IS NULL
		ORDER BY rr."RightID"`)
	rrows, err := r.DB.QueryContext(ctx, rightsQ, u.UserID)
	if err != nil {
		return err
	}
	defer rrows.Close()
	for rrows.Next() {
		var rid int
		if err := rrows.Scan(&rid); err != nil {
			return err
		}
		u.Rights = append(u.Rights, rid)
	}
	return rrows.Err()
}

func (r *UserRepo) HasRight(ctx context.Context, userID int64, rightID int) (bool, error) {
	q := r.DB.Rebind(`
		SELECT 1
		FROM "tblUserRole" ur
		JOIN "tblRoleRight" rr ON rr."RoleID" = ur."RoleID"
		WHERE ur."UserID" = ? AND rr."RightID" = ?
		  AND ur."ValidityTo" IS NULL AND rr."ValidityTo" IS NULL
		LIMIT 1`)
	var x int
	err := r.DB.QueryRowContext(ctx, q, userID, rightID).Scan(&x)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
