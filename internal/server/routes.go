package server

import (
	"database/sql"
	"log/slog"

	productsv1 "vertical-slice-arch/internal/products/v1"
	"github.com/go-chi/chi/v5"
)

func AllRoutes(r chi.Router, db *sql.DB, log *slog.Logger) {

	r.Route("/api", func(r chi.Router) {

		r.Route("/v1", func(r chi.Router) {

			productsv1.RegisterRoutes(r, db, log)

		})

	})
}
