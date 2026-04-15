package products

import (
	"net/http"

	"vertical-slice-arch/pkg/response"

	"log/slog"
)

func ListProductsHandler(service *Service, log *slog.Logger) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()

		products, err := service.List(ctx)

		if err != nil {

			log.Error("list products error", "error", err)

			response.Error(w, 500, "internal error")
			return
		}

		response.JSON(w, 200, products)
	}
}