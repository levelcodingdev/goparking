package parkingsessions

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/levelcodingdev/goparking/internal/config"
)

type ParkingSessionRepository interface {
	FindActiveByUserID(ctx context.Context, userID int64) (*ParkingSession, error)
	End(ctx context.Context, id int64) error
}

type Service struct {
	parkingSessions ParkingSessionRepository
	cfg             config.Config
}

func NewService(
	parkingSessions ParkingSessionRepository,
	cfg config.Config,
) *Service {
	return &Service{
		parkingSessions: parkingSessions,
		cfg:             cfg,
	}
}

func (s *Service) EndParkingSession(
	ctx context.Context,
	userID int64,
) error {

	session, err := s.parkingSessions.FindActiveByUserID(
		ctx,
		userID,
	)

	if err != nil {

		if errors.Is(
			err,
			pgx.ErrNoRows,
		) {
			return ErrNoActiveParkingSession
		}

		return err
	}

	return s.parkingSessions.End(
		ctx,
		session.ID,
	)
}
