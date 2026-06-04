package middleware

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"openimis-custom/backend/internal/auth"
)

type ctxKey int

const userCtxKey ctxKey = 1

func WithJWT(j *auth.JWT) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if !strings.HasPrefix(h, "Bearer ") {
				http.Error(w, "missing bearer token", http.StatusUnauthorized)
				return
			}
			claims, err := j.Parse(strings.TrimPrefix(h, "Bearer "))
			if err != nil {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), userCtxKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func ClaimsFromContext(ctx context.Context) *auth.Claims {
	c, _ := ctx.Value(userCtxKey).(*auth.Claims)
	return c
}

// RightChecker is satisfied by *repo.UserRepo; broken out as an interface so the
// middleware package doesn't import repo (avoid an import cycle).
type RightChecker interface {
	HasRight(ctx context.Context, userID int64, rightID int) (bool, error)
}

// WithRight enforces that the JWT's user holds the given openIMIS right
// (e.g. 111002 = claim create). Must be chained AFTER WithJWT.
func WithRight(checker RightChecker, rightID int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := ClaimsFromContext(r.Context())
			if c == nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			ok, err := checker.HasRight(r.Context(), c.UserID, rightID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if !ok {
				http.Error(w, "missing right "+strconv.Itoa(rightID), http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// PageParams reads ?page=1&pageSize=20 with sane defaults & caps.
// Filters specific to a resource are read directly off r.URL.Query() in the
// handler/repo; this struct only carries the universal bits.
type PageParams struct {
	Page     int
	PageSize int
	Offset   int
	Search   string
	Query    url.Values // for resource-specific filters
}

func ReadPageParams(r *http.Request) PageParams {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	size, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	if size < 1 {
		size = 20
	}
	if size > 200 {
		size = 200
	}
	return PageParams{
		Page:     page,
		PageSize: size,
		Offset:   (page - 1) * size,
		Search:   strings.TrimSpace(r.URL.Query().Get("q")),
		Query:    r.URL.Query(),
	}
}
