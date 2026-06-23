package workers

import (
	"context"
	"log"
	"time"
)

type RefreshTokenCleaner interface {
	DeleteExpired(ctx context.Context) (int64, error)
}

type RefreshTokenCleanupWorker struct {
	repo RefreshTokenCleaner
}

func NewRefreshTokenCleanupWorker(repo RefreshTokenCleaner) *RefreshTokenCleanupWorker {
	return &RefreshTokenCleanupWorker{
		repo: repo,
	}
}

func (w *RefreshTokenCleanupWorker) Start(ctx context.Context) {
	w.cleanup(ctx)

	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.cleanup(ctx)
		}
	}
}

func (w *RefreshTokenCleanupWorker) cleanup(ctx context.Context) {
	count, err := w.repo.DeleteExpired(ctx)

	if err != nil {
		log.Printf("refresh token cleanup worker: %v", err)
		return
	}

	if count > 0 {
		log.Printf("deleted %d expired refresh tokens", count)
	}
}
