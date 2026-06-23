package workers

import (
	"context"
	"log"
	"time"

	"github.com/levelcodingdev/goparking/internal/reservations"
)

type ReservationExpirer interface {
	ExpireReservations(ctx context.Context) (int64, error)
}

type ReservationExpiryWorker struct {
	repo ReservationExpirer
}

func NewReservationExpiryWorker(repo *reservations.Repository) *ReservationExpiryWorker {
	return &ReservationExpiryWorker{
		repo: repo,
	}
}

func (w *ReservationExpiryWorker) Start(
	ctx context.Context,
) {
	ticker := time.NewTicker(time.Minute)

	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			count, err := w.repo.ExpireReservations(ctx)

			if err != nil {
				log.Printf("reservation expiry worker: %v", err)
				continue
			}

			if count > 0 {
				log.Printf("expired %d reservations", count)
			}
		}
	}
}
