package repo

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"openimis-custom/backend/internal/db"
	"openimis-custom/backend/internal/middleware"
	"openimis-custom/backend/internal/models"
)

type ClaimRepo struct{ DB *db.DB }

// ---------- list ----------

type claimFilters struct {
	whereSQL string
	args     []any
}

func (r *ClaimRepo) buildFilters(p middleware.PageParams, restrictInsureeID *int64) claimFilters {
	where := []string{`c."ValidityTo" IS NULL`}
	var args []any
	like := likeOp(r.DB)

	if restrictInsureeID != nil {
		where = append(where, `c."InsureeID" = ?`)
		args = append(args, *restrictInsureeID)
	}
	if p.Search != "" {
		where = append(where, `(c."ClaimCode" `+like+` ? OR i."CHFID" `+like+` ?)`)
		s := "%" + p.Search + "%"
		args = append(args, s, s)
	}
	if v := p.Query.Get("status"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			where = append(where, `c."ClaimStatus" = ?`)
			args = append(args, n)
		}
	}
	if v := p.Query.Get("dateFrom"); v != "" {
		where = append(where, `c."DateClaimed" >= ?`)
		args = append(args, v)
	}
	if v := p.Query.Get("dateTo"); v != "" {
		where = append(where, `c."DateClaimed" <= ?`)
		args = append(args, v)
	}
	if v := p.Query.Get("hfId"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			where = append(where, `c."HFID" = ?`)
			args = append(args, n)
		}
	}
	return claimFilters{whereSQL: strings.Join(where, " AND "), args: args}
}

func (r *ClaimRepo) List(ctx context.Context, p middleware.PageParams) (*models.Page[models.Claim], error) {
	return r.list(ctx, p, nil)
}

func (r *ClaimRepo) ListByInsuree(ctx context.Context, p middleware.PageParams, insureeID int64) (*models.Page[models.Claim], error) {
	return r.list(ctx, p, &insureeID)
}

func (r *ClaimRepo) list(ctx context.Context, p middleware.PageParams, restrictInsureeID *int64) (*models.Page[models.Claim], error) {
	f := r.buildFilters(p, restrictInsureeID)

	countQ := r.DB.Rebind(`
		SELECT COUNT(*)
		FROM "tblClaim" c
		LEFT JOIN "tblInsuree" i ON i."InsureeID" = c."InsureeID"
		WHERE ` + f.whereSQL)
	var total int
	if err := r.DB.QueryRowContext(ctx, countQ, f.args...).Scan(&total); err != nil {
		return nil, err
	}

	// NULLS LAST is Postgres-only syntax. MSSQL DESC already places NULLs
	// last by default, so we just omit the clause there.
	orderBy := `ORDER BY c."DateClaimed" DESC NULLS LAST, c."ClaimID" DESC`
	if r.DB.Driver == db.MSSQL {
		orderBy = `ORDER BY c."DateClaimed" DESC, c."ClaimID" DESC`
	}
	listQ := `
		SELECT ` + claimSelectCols(r.DB) + `
		FROM "tblClaim" c
		LEFT JOIN "tblInsuree" i ON i."InsureeID" = c."InsureeID"
		LEFT JOIN "tblHF" hf ON hf."HfID" = c."HFID"
		WHERE ` + f.whereSQL + `
		` + orderBy
	listQ = r.DB.Rebind(r.DB.Paginate(listQ, p.PageSize, p.Offset))

	rows, err := r.DB.QueryContext(ctx, listQ, f.args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []models.Claim{}
	for rows.Next() {
		it, err := scanClaim(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	totalPages := (total + p.PageSize - 1) / p.PageSize
	return &models.Page[models.Claim]{
		Items: items, Total: total, Page: p.Page, PageSize: p.PageSize, TotalPages: totalPages,
	}, rows.Err()
}

// ---------- detail ----------

func (r *ClaimRepo) GetByID(ctx context.Context, id int64) (*models.ClaimDetail, error) {
	q := r.DB.Rebind(`
		SELECT ` + claimSelectCols(r.DB) + `
		FROM "tblClaim" c
		LEFT JOIN "tblInsuree" i ON i."InsureeID" = c."InsureeID"
		LEFT JOIN "tblHF" hf ON hf."HfID" = c."HFID"
		WHERE c."ClaimID" = ? AND c."ValidityTo" IS NULL`)
	row := r.DB.QueryRowContext(ctx, q, id)
	head, err := scanClaim(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	items, err := r.lines(ctx, id, `"tblClaimItems"`, `"ItemCode"`, `"ItemName"`, `"ClaimItemID"`)
	if err != nil {
		return nil, err
	}
	services, err := r.lines(ctx, id, `"tblClaimServices"`, `"ServiceCode"`, `"ServiceName"`, `"ClaimServiceID"`)
	if err != nil {
		return nil, err
	}
	return &models.ClaimDetail{Claim: head, Items: items, Services: services}, nil
}

func (r *ClaimRepo) lines(ctx context.Context, claimID int64, table, codeCol, nameCol, idCol string) ([]models.ClaimLine, error) {
	q := r.DB.Rebind(`
		SELECT ` + idCol + `, ` + codeCol + `, ` + nameCol + `,
		       "QtyProvided", "PriceAsked", "PriceApproved", "Status"
		FROM ` + table + `
		WHERE "ClaimID" = ? AND "ValidityTo" IS NULL
		ORDER BY ` + idCol)
	rows, err := r.DB.QueryContext(ctx, q, claimID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.ClaimLine{}
	for rows.Next() {
		var l models.ClaimLine
		if err := rows.Scan(&l.ID, &l.Code, &l.Name, &l.QtyProvided, &l.PriceAsked, &l.PriceApproved, &l.Status); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// ---------- create ----------

// Create inserts a claim header + items + services in a single transaction.
// Lookup codes/names for items & services are denormalized into tblClaimItems
// / tblClaimServices so the detail page keeps working without joins.
func (r *ClaimRepo) Create(ctx context.Context, p models.ClaimCreate) (int64, error) {
	claimed := 0.0
	for _, l := range p.Items {
		claimed += l.QtyProvided * l.PriceAsked
	}
	for _, l := range p.Services {
		claimed += l.QtyProvided * l.PriceAsked
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	hdr := r.DB.Rebind(`
		INSERT INTO "tblClaim"
		  ("ClaimCode","HFID","InsureeID","ClaimAdminID","DateClaimed","DateFrom","DateTo",
		   "VisitType","ICDID","ICD1ID","ICD2ID","ICD3ID","ICD4ID","GuaranteeID","Explanation",
		   "ClaimStatus","Claimed")
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		RETURNING "ClaimID"`)
	var claimID int64
	if err := tx.QueryRowContext(ctx, hdr,
		p.ClaimCode, p.HFID, p.InsureeID, p.ClaimAdminID, p.DateClaimed, p.DateFrom, p.DateTo,
		p.VisitType, p.ICDID, p.ICD1ID, p.ICD2ID, p.ICD3ID, p.ICD4ID, nullable(p.GuaranteeID), nullable(p.Explanation),
		2, claimed, // 2 = Entered (matches openIMIS newClaim.status default)
	).Scan(&claimID); err != nil {
		return 0, err
	}

	if err := insertLines(ctx, tx, r.DB, claimID, p.Items, true); err != nil {
		return 0, err
	}
	if err := insertLines(ctx, tx, r.DB, claimID, p.Services, false); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return claimID, nil
}

func insertLines(ctx context.Context, tx *sql.Tx, d *db.DB, claimID int64,
	lines []models.ClaimLineCreate, isItem bool) error {
	if len(lines) == 0 {
		return nil
	}
	var sql string
	if isItem {
		sql = d.Rebind(`
			INSERT INTO "tblClaimItems"
			  ("ClaimID","ItemID","ItemCode","ItemName","QtyProvided","PriceAsked","Status")
			SELECT ?, i."ItemID", i."ItemCode", i."ItemName", ?, ?, 1
			FROM "tblItems" i WHERE i."ItemID" = ? AND i."ValidityTo" IS NULL`)
	} else {
		sql = d.Rebind(`
			INSERT INTO "tblClaimServices"
			  ("ClaimID","ServiceID","ServiceCode","ServiceName","QtyProvided","PriceAsked","Status")
			SELECT ?, s."ServiceID", s."ServiceCode", s."ServiceName", ?, ?, 1
			FROM "tblServices" s WHERE s."ServiceID" = ? AND s."ValidityTo" IS NULL`)
	}
	for _, l := range lines {
		res, err := tx.ExecContext(ctx, sql, claimID, l.QtyProvided, l.PriceAsked, l.LookupID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return errors.New("lookup row not found for one of the lines")
		}
	}
	return nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// ---------- scan helpers ----------

func claimSelectCols(d *db.DB) string {
	// String concat is dialect-specific: || in Postgres, + in MSSQL.
	concat := `COALESCE(i."LastName", '') || ' ' || COALESCE(i."OtherNames", '')`
	if d.Driver == db.MSSQL {
		concat = `ISNULL(i."LastName", '') + ' ' + ISNULL(i."OtherNames", '')`
	}
	return `c."ClaimID", c."ClaimUUID", c."ClaimCode", c."DateClaimed", c."DateProcessed",
	        c."ClaimStatus", c."Claimed", c."Approved", c."ReviewStatus", c."FeedbackStatus",
	        c."HFID", COALESCE(hf."HFCode", ''), COALESCE(hf."HFName", ''),
	        c."InsureeID", COALESCE(i."CHFID", ''),
	        ` + concat
}

func scanClaim(s interface {
	Scan(dest ...any) error
}) (models.Claim, error) {
	var it models.Claim
	err := s.Scan(&it.ClaimID, &it.ClaimUUID, &it.ClaimCode, &it.DateClaimed, &it.DateProcessed,
		&it.ClaimStatus, &it.Claimed, &it.Approved, &it.ReviewStatus, &it.FeedbackStatus,
		&it.HFID, &it.HFCode, &it.HFName,
		&it.InsureeID, &it.InsureeCHFID, &it.InsureeFullName)
	return it, err
}
