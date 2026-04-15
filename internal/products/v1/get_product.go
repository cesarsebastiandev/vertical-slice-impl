package products

import (
	"net/http"
	"strconv"

	"vertical-slice-arch/pkg/response"

	"github.com/go-chi/chi/v5"
	"log/slog"
)

func GetProductHandler(service *Service, log *slog.Logger) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()

		idParam := chi.URLParam(r, "id")

		id, err := strconv.ParseInt(idParam, 10, 64)

		if err != nil {
			response.Error(w, 400, "invalid id")
			return
		}

		product, err := service.Get(ctx, id)

		if err != nil {
			log.Error("product not found", "id", id)

			response.Error(w, 404, "product not found")
			return
		}

		response.JSON(w, 200, product)
	}
}