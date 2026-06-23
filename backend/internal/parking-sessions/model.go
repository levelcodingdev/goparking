package parkingsessions

import "time"

type ParkingSession struct {
	ID            int64
	UserID        int64
	SpotID        int64
	ReservationID int64
	StartedAt     time.Time
	EndedAt       time.Time
	CreatedAt     time.Time
}
