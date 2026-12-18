package http

import (
	"errors"
	"net/http"

	"github.com/Victor118/ads-kafka/ads/internal/cmd/ads-api/domain"
	"github.com/Victor118/ads-kafka/ads/internal/cmd/ads-api/usecase"
	"github.com/Victor118/ads-kafka/common/middleware"
)

func handlerDeleteAd(deleteAd usecase.DeleteAdFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		adID, err := adIDFromURL(r)
		if err != nil {
			rw.WriteHeader(http.StatusBadRequest)

			return
		}

		userID := middleware.UserIDFromRequest(r)
		err = deleteAd(r.Context(), usecase.DeleteAdRequest{
			ID:          adID,
			RequesterID: userID,
		})

		switch {
		case err == nil:
			rw.WriteHeader(http.StatusNoContent)
		case errors.Is(err, domain.ErrAdNotFound):
			rw.WriteHeader(http.StatusNotFound)
		case errors.Is(err, domain.ErrNotOwner):
			rw.WriteHeader(http.StatusForbidden)
		default:
			rw.WriteHeader(http.StatusInternalServerError)
		}
	}
}
