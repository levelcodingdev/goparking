package reservations

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/levelcodingdev/goparking/internal/config"
	parkingsessions "github.com/levelcodingdev/goparking/internal/parking-sessions"
	parkingspots "github.com/levelcodingdev/goparking/internal/parking-spots"
)

type ReservationRepository interface {
	Create(
		ctx context.Context,
		userID int64,
		spotID int64,
		expiresAt time.Time,
	) (*Reservation, error)

	FindByIDForUpdateTx(
		ctx context.Context,
		tx pgx.Tx,
		id int64,
	) (*Reservation, error)

	FindActiveByID(
		ctx context.Context,
		id int64,
	) (*Reservation, error)

	Cancel(
		ctx context.Context,
		id int64,
	) error

	ExpireTx(
		ctx context.Context,
		tx pgx.Tx,
		id int64,
	) error

	ConfirmTx(
		ctx context.Context,
		tx pgx.Tx,
		id int64,
	) error
}

type ParkingSpotRepository interface {
	FindActiveByID(ctx context.Context, id int64) (*parkingspots.ParkingSpot, error)
}

type ParkingSessionRepository interface {
	FindActiveByUserID(
		ctx context.Context,
		userID int64,
	) (*parkingsessions.ParkingSession, error)

	CreateTx(
		ctx context.Context,
		tx pgx.Tx,
		userID int64,
		spotID int64,
		reservationID int64,
	) error
}

type Service struct {
	db              *pgxpool.Pool
	reservations    ReservationRepository
	parkingSpots    ParkingSpotRepository
	parkingSessions ParkingSessionRepository
	cfg             config.Config
}

func NewService(
	reservations ReservationRepository,
	parkingSpots ParkingSpotRepository,
	parkingSessions ParkingSessionRepository,
	cfg config.Config,
	db *pgxpool.Pool,
) *Service {
	return &Service{
		reservations:    reservations,
		parkingSpots:    parkingSpots,
		parkingSessions: parkingSessions,
		cfg:             cfg,
		db:              db,
	}
}

func (s *Service) CreateReservation(ctx context.Context, userID int64, spotID int64) (*Reservation, error) {
	_, err := s.parkingSessions.FindActiveByUserID(ctx, userID)

	if err == nil {
		return nil, ErrUserAlreadyParked
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	_, err = s.parkingSpots.FindActiveByID(
		ctx,
		spotID,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSpotNotFound
		}

		return nil, err
	}

	return s.reservations.Create(
		ctx,
		userID,
		spotID,
		time.Now().Add(15*time.Minute),
	)

}

func (s *Service) ConfirmReservation(ctx context.Context, userID int64, reservationID int64) error {

	tx, err := s.db.Begin(ctx)

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	reservation, err := s.reservations.FindByIDForUpdateTx(ctx, tx, reservationID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrReservationNotFound
		}

		return err
	}

	if reservation.UserID != userID {
		return ErrReservationNotOwned
	}

	if reservation.Status == ReservationCancelled {
		return ErrReservationCancelled
	}

	if reservation.Status == ReservationConfirmed {
		return ErrReservationAlreadyConfirmed
	}

	if reservation.Status == ReservationExpired {
		return ErrReservationExpired
	}

	if reservation.ExpiresAt.Before(time.Now()) {
		// we need to expire the reservation if expired
		err := s.reservations.ExpireTx(
			ctx,
			tx,
			reservation.ID,
		)

		if err != nil {
			return err
		}

		return ErrReservationExpired
	}

	err = s.reservations.ConfirmTx(ctx, tx, reservation.ID)

	if err != nil {
		return err
	}

	err = s.parkingSessions.CreateTx(ctx, tx, reservation.UserID, reservation.SpotID, reservation.ID)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *Service) CancelReservation(ctx context.Context, userID int64, reservationID int64) error {
	reservation, err := s.reservations.FindActiveByID(ctx, reservationID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrReservationNotFound
		}

		return err
	}

	if reservation.UserID != userID {
		return ErrReservationNotOwned
	}

	return s.reservations.Cancel(ctx, reservationID)

}
