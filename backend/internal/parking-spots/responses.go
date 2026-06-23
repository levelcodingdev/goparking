package parkingspots

import "time"

type ParkingSpotResponse struct {
	ID         int64     `json:"id"`
	SpotNumber string    `json:"spotNumber"`
	IsActive   bool      `json:"isActive"`
	CreatedAt  time.Time `json:"createdAt"`

	Status               string     `json:"status"`
	ReservationID        *int64     `json:"reservationId,omitempty"`
	ReservedByMe         bool       `json:"reservedByMe"`
	ReservationExpiresAt *time.Time `json:"reservationExpiresAt,omitempty"`
	SessionID            *int64     `json:"sessionId,omitempty"`
	OccupiedByMe         bool       `json:"occupiedByMe"`
	StartedAt            *time.Time `json:"startedAt,omitempty"`
	CanReserve           bool       `json:"canReserve"`
}
