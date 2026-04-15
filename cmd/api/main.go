package main

import (
	"net/http"
	"time"

	"vertical-slice-arch/internal/middleware"
	"vertical-slice-arch/internal/platform/database"
	"vertical-slice-arch/internal/platform/logger"
	"vertical-slice-arch/internal/server"
	"vertical-slice-arch/internal/platform/config" 
	"vertical-slice-arch/internal/platform/migrations"

	"github.com/go-chi/chi/v5"
)

func main() {

	log := logger.New()
	
	cfg := config.Load()

	db := database.NewPostgres(cfg.DBUrl)
	
	migrations.Run(cfg.DBUrl)

	r := chi.NewRouter()

	r.Use(middleware.Logging(log))

	server.AllRoutes(r, db, log)


	srv := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Info("server running on :8080")

	err := srv.ListenAndServe()
	if err != nil {
		log.Error(err.Error())
	}
}