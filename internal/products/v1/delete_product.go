package products

import (
	"net/http"
	"strconv"

	"vertical-slice-arch/pkg/response"

	"github.com/go-chi/chi/v5"
	"log/slog"
)

func DeleteProductHandler(service *Service, log *slog.Logger) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()

		idParam := chi.URLParam(r, "id")

		id, err := strconv.ParseInt(idParam, 10, 64)

		if err != nil {
			response.Error(w, 400, "invalid id")
			return
		}

		err = service.Delete(ctx, id)

		if err != nil {

			log.Error("delete failed", "id", id)

			response.Error(w, 500, "delete failed")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}