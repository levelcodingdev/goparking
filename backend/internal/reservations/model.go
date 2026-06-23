package reservations

import "time"

type ReservationStatus string

const (
	ReservationActive    ReservationStatus = "active"
	ReservationConfirmed ReservationStatus = "confirmed"
	ReservationCancelled ReservationStatus = "cancelled"
	ReservationExpired   ReservationStatus = "expired"
)

type Reservation struct {
	ID          int64
	UserID      int64
	SpotID      int64
	Status      ReservationStatus
	ExpiresAt   time.Time
	CancelledAt time.Time
	ConfirmedAt time.Time
	CreatedAt   time.Time
}
