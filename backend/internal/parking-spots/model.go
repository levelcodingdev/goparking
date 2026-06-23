package parkingspots

import "time"

type ParkingSpot struct {
	ID         int64
	SpotNumber string
	IsActive   bool
	CreatedAt  time.Time
}
