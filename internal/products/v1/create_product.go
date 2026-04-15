package products

import (
	"encoding/json"
	"net/http"

	"log/slog"
)

type CreateProductRequest struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

func CreateProductHandler(service *Service, log *slog.Logger) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()

		var req CreateProductRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", 400)
			return
		}

		product, err := service.Create(ctx, req.Name, req.Price)

		if err != nil {

			log.Error("create product failed", "error", err)

			http.Error(w, "internal error", 500)
			return
		}

		log.Info("product created", "id", product.ID)

		json.NewEncoder(w).Encode(product)
	}
}