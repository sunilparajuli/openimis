package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"openimis-custom/backend/internal/auth"
	"openimis-custom/backend/internal/middleware"
	"openimis-custom/backend/internal/models"
	"openimis-custom/backend/internal/repo"
)

type Deps struct {
	JWT      *auth.JWT
	Users    *repo.UserRepo
	Insurees *repo.InsureeRepo
	Claims   *repo.ClaimRepo
	Lookups  *repo.LookupRepo
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (d *Deps) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.Username == "" || req.Password == "" {
		writeErr(w, http.StatusBadRequest, "username and password required")
		return
	}

	u, hash, err := d.Users.FindByLogin(r.Context(), req.Username)
	if errors.Is(err, repo.ErrNotFound) {
		writeErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := auth.VerifyPassword(hash, req.Password); err != nil {
		writeErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	tok, err := d.JWT.Issue(u.UserID, u.LoginName)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": tok, "user": u})
}

func (d *Deps) Me(w http.ResponseWriter, r *http.Request) {
	c := middleware.ClaimsFromContext(r.Context())
	u, err := d.Users.GetByID(r.Context(), c.UserID)
	if err != nil {
		writeErr(w, http.StatusNotFound, "user not found")
		return
	}
	if err := d.Users.LoadRolesAndRights(r.Context(), u); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// ---------- lookups ----------

func (d *Deps) lookupHandler(fn func(ctx context.Context, q string, limit int) ([]models.Lookup, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		out, err := fn(r.Context(), q, limit)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func (d *Deps) Items(w http.ResponseWriter, r *http.Request) {
	d.lookupHandler(d.Lookups.Items)(w, r)
}
func (d *Deps) Services(w http.ResponseWriter, r *http.Request) {
	d.lookupHandler(d.Lookups.Services)(w, r)
}
func (d *Deps) Diagnoses(w http.ResponseWriter, r *http.Request) {
	d.lookupHandler(d.Lookups.Diagnoses)(w, r)
}
func (d *Deps) ClaimAdmins(w http.ResponseWriter, r *http.Request) {
	d.lookupHandler(d.Lookups.ClaimAdmins)(w, r)
}
func (d *Deps) HealthFacilities(w http.ResponseWriter, r *http.Request) {
	d.lookupHandler(d.Lookups.HealthFacilities)(w, r)
}

// ---------- create claim ----------

func (d *Deps) CreateClaim(w http.ResponseWriter, r *http.Request) {
	var p models.ClaimCreate
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	if msg := validateClaimCreate(p); msg != "" {
		writeErr(w, http.StatusBadRequest, msg)
		return
	}
	id, err := d.Claims.Create(r.Context(), p)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	c, err := d.Claims.GetByID(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func validateClaimCreate(p models.ClaimCreate) string {
	switch {
	case p.ClaimCode == "":
		return "claimCode required"
	case p.HFID == 0:
		return "hfId required"
	case p.InsureeID == 0:
		return "insureeId required"
	case p.ICDID == 0:
		return "icdId (main diagnosis) required"
	case p.DateClaimed == "":
		return "dateClaimed required"
	case p.DateFrom == "":
		return "dateFrom required"
	case p.VisitType == "":
		return "visitType required"
	}
	if p.DateTo != nil && *p.DateTo != "" {
		if *p.DateTo < p.DateFrom {
			return "dateTo must be on or after dateFrom"
		}
		if *p.DateTo > p.DateClaimed {
			return "dateTo must be on or before dateClaimed"
		}
	}
	if p.DateClaimed < p.DateFrom {
		return "dateClaimed must be on or after dateFrom"
	}
	if len(p.Items)+len(p.Services) == 0 {
		return "at least one item or service is required"
	}
	for i, l := range append(append([]models.ClaimLineCreate{}, p.Items...), p.Services...) {
		if l.LookupID == 0 || l.QtyProvided <= 0 || l.PriceAsked < 0 {
			return "invalid line at position " + strconv.Itoa(i)
		}
	}
	return ""
}

func (d *Deps) ListInsurees(w http.ResponseWriter, r *http.Request) {
	page, err := d.Insurees.List(r.Context(), middleware.ReadPageParams(r))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (d *Deps) GetInsuree(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	ins, err := d.Insurees.GetByID(r.Context(), id)
	if errors.Is(err, repo.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "insuree not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ins)
}

func (d *Deps) ListInsureeClaims(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	page, err := d.Claims.ListByInsuree(r.Context(), middleware.ReadPageParams(r), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (d *Deps) ListClaims(w http.ResponseWriter, r *http.Request) {
	page, err := d.Claims.List(r.Context(), middleware.ReadPageParams(r))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (d *Deps) GetClaim(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	c, err := d.Claims.GetByID(r.Context(), id)
	if errors.Is(err, repo.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "claim not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

func Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
