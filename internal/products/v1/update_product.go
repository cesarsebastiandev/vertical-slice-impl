package products

import (
	"encoding/json"
	"net/http"
	"strconv"

	"vertical-slice-arch/pkg/response"

	"github.com/go-chi/chi/v5"
	"log/slog"
)

type UpdateProductRequest struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

func UpdateProductHandler(service *Service, log *slog.Logger) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()

		idParam := chi.URLParam(r, "id")

		id, err := strconv.ParseInt(idParam, 10, 64)

		if err != nil {
			response.Error(w, 400, "invalid id")
			return
		}

		var req UpdateProductRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, 400, "invalid body")
			return
		}

		product := &Product{
			ID:    id,
			Name:  req.Name,
			Price: req.Price,
		}

		err = service.repo.Update(ctx, product)

		if err != nil {

			log.Error("update failed", "error", err)

			response.Error(w, 500, "update failed")
			return
		}

		response.JSON(w, 200, product)
	}
}