package parkingspots

import (
	"encoding/json"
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

func (h *Handler) GetParkingSpots(w http.ResponseWriter, r *http.Request) {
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

	response, err := h.service.GetParkingSpots(r.Context(), userID)

	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
	}

	w.Header().Set("Content-type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(
			w,
			"something went wrong",
			http.StatusInternalServerError,
		)
	}

}
