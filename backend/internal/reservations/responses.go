package reservations

import "time"

type CreateReservationResponse struct {
	ID        int64     `json:"id"`
	ExpiresAt time.Time `json:"expiresAt"`
}
