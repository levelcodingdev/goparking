package users

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{
		service: s,
	}
}

func (h *Handler) GetAll(
	w http.ResponseWriter,
	r *http.Request,
) {
	users, err := h.service.GetAll(r.Context())

	if err != nil {
		http.Error(
			w,
			"something went wrong",
			http.StatusInternalServerError,
		)

		return
	}

	response := make([]GetAllUsersResponse, 0, len(users))
	for _, user := range users {
		response = append(response, GetAllUsersResponse{
			ID:        user.ID,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
		})
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(
		http.StatusOK,
	)

	json.NewEncoder(w).Encode(
		response,
	)
}
