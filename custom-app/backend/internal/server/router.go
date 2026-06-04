package server

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"openimis-custom/backend/internal/config"
	"openimis-custom/backend/internal/handlers"
	"openimis-custom/backend/internal/middleware"
)

func New(cfg config.Config, d *handlers.Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/health", handlers.Health)

	r.Route("/api/v1", func(r chi.Router) {
		// public
		r.Post("/auth/login", d.Login)

		// protected
		r.Group(func(r chi.Router) {
			r.Use(middleware.WithJWT(d.JWT))
			r.Get("/me", d.Me)

			r.Get("/insurees", d.ListInsurees)
			r.Get("/insurees/{id}", d.GetInsuree)
			r.Get("/insurees/{id}/claims", d.ListInsureeClaims)

			r.Get("/claims", d.ListClaims)
			r.Get("/claims/{id}", d.GetClaim)

			// Pickers for the claim entry form
			r.Get("/items", d.Items)
			r.Get("/services", d.Services)
			r.Get("/diagnoses", d.Diagnoses)
			r.Get("/claim-admins", d.ClaimAdmins)
			r.Get("/health-facilities", d.HealthFacilities)

			// Claim create — requires openIMIS right 111002
			r.With(middleware.WithRight(d.Users, 111002)).
				Post("/claims", d.CreateClaim)
		})
	})
	return r
}
