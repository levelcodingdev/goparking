package parkingsessions

import (
	"errors"
	"net/http"

	"github.com/levelcodingdev/goparking/internal/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{
		service: s,
	}
}

func (h *Handler) End(
	w http.ResponseWriter,
	r *http.Request,
) {

	userID, ok := middleware.UserIDFromContext(
		r.Context(),
	)

	if !ok {
		http.Error(
			w,
			"unauthorized",
			http.StatusUnauthorized,
		)

		return
	}

	err := h.service.EndParkingSession(
		r.Context(),
		userID,
	)

	if err != nil {

		switch {

		case errors.Is(
			err,
			ErrNoActiveParkingSession,
		):
			http.Error(
				w,
				err.Error(),
				http.StatusNotFound,
			)

		default:
			http.Error(
				w,
				"internal server error",
				http.StatusInternalServerError,
			)
		}

		return
	}

	w.WriteHeader(
		http.StatusNoContent,
	)
}
