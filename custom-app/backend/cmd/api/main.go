package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"openimis-custom/backend/internal/auth"
	"openimis-custom/backend/internal/config"
	"openimis-custom/backend/internal/db"
	"openimis-custom/backend/internal/handlers"
	"openimis-custom/backend/internal/repo"
	"openimis-custom/backend/internal/server"
)

func main() {
	_ = godotenv.Load() // .env in cwd is optional
	cfg := config.Load()

	if cfg.DBDSN == "" {
		log.Fatal("DB_DSN is required")
	}

	database, err := db.Open(cfg.DBDriver, cfg.DBDSN)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer database.Close()
	log.Printf("connected to %s", cfg.DBDriver)

	deps := &handlers.Deps{
		JWT:      auth.NewJWT(cfg.JWTSecret, cfg.JWTTTLHours),
		Users:    &repo.UserRepo{DB: database},
		Insurees: &repo.InsureeRepo{DB: database},
		Claims:   &repo.ClaimRepo{DB: database},
	}

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           server.New(cfg, deps),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Println("shutdown complete")
}
