package products

import (
	"database/sql"
	"log/slog"

	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, db *sql.DB, log *slog.Logger) {

	repo := NewRepository(db)

	service := NewService(repo)

	r.Route("/products", func(r chi.Router) {

		r.Post("/", CreateProductHandler(service, log))

		r.Get("/", ListProductsHandler(service, log))

		r.Get("/{id}", GetProductHandler(service, log))

		r.Put("/{id}", UpdateProductHandler(service, log))

		r.Delete("/{id}", DeleteProductHandler(service, log))
	})
}