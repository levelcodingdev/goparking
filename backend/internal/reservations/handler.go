package reservations

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi"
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

func (h *Handler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := middleware.UserIDFromContext(r.Context())

	if !ok {
		http.Error(
			w,
			"unauthorized",
			http.StatusUnauthorized,
		)
		return
	}

	var req CreateReservationRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(
			w,
			"invalid request",
			http.StatusBadRequest,
		)

		return
	}

	reservation, err := h.service.CreateReservation(r.Context(), userID, req.SpotID)
	if err != nil {
		switch {
		case errors.Is(err, ErrSpotNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(
			err,
			ErrSpotAlreadyReserved,
		):
			http.Error(
				w,
				err.Error(),
				http.StatusConflict,
			)

		case errors.Is(
			err,
			ErrUserAlreadyReserved,
		):
			http.Error(
				w,
				err.Error(),
				http.StatusConflict,
			)

		case errors.Is(
			err,
			ErrUserAlreadyParked,
		):
			http.Error(
				w,
				err.Error(),
				http.StatusConflict,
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

	response := CreateReservationResponse{
		ID:        reservation.ID,
		ExpiresAt: reservation.ExpiresAt,
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(
		http.StatusCreated,
	)

	json.NewEncoder(w).Encode(
		response,
	)
}

func (h *Handler) Confirm(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := middleware.UserIDFromContext(r.Context())

	if !ok {
		http.Error(
			w,
			"unauthorized",
			http.StatusUnauthorized,
		)
		return
	}

	reservationID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil {
		http.Error(
			w,
			"something went wrong",
			http.StatusBadRequest,
		)
		return
	}

	err = h.service.ConfirmReservation(r.Context(), userID, reservationID)

	if err != nil {
		writeReservationError(w, err)
		return
	}

	w.WriteHeader(
		http.StatusNoContent,
	)
}

func (h *Handler) Cancel(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := middleware.UserIDFromContext(r.Context())

	if !ok {
		http.Error(
			w,
			"unauthorized",
			http.StatusUnauthorized,
		)
		return
	}

	reservationID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil {
		http.Error(
			w,
			"something went wrong",
			http.StatusBadRequest,
		)
		return
	}

	err = h.service.CancelReservation(r.Context(), userID, reservationID)

	if err != nil {
		writeReservationError(w, err)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(
		http.StatusNoContent,
	)
}

func writeReservationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrReservationNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrReservationNotOwned):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, ErrReservationExpired):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, ErrReservationCancelled):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, ErrReservationAlreadyConfirmed):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
