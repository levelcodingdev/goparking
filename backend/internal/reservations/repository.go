package reservations

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	parkingsessions "github.com/levelcodingdev/goparking/internal/parking-sessions"
	parkingspots "github.com/levelcodingdev/goparking/internal/parking-spots"
)

type Repository struct {
	db *pgxpool.Pool
}

var _ ReservationRepository = (*Repository)(nil)
var _ ParkingSpotRepository = (*parkingspots.Repository)(nil)
var _ ParkingSessionRepository = (*parkingsessions.Repository)(nil)

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(
	ctx context.Context,
	userID int64,
	spotID int64,
	expiresAt time.Time,
) (*Reservation, error) {
	var reservation Reservation

	err := r.db.QueryRow(
		ctx,
		`INSERT INTO reservations(
			user_id,
			spot_id,
			expires_at
		) VALUES ($1, $2, $3) RETURNING id, user_id, spot_id, expires_at`,
		userID, spotID, expiresAt,
	).Scan(
		&reservation.ID,
		&reservation.UserID,
		&reservation.SpotID,
		&reservation.ExpiresAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				switch pgErr.ConstraintName {
				case "idx_active_reservation_spot":
					return nil, ErrSpotAlreadyReserved
				case "idx_active_reservation_user":
					return nil, ErrUserAlreadyReserved
				}
			}
		}

		return nil, err
	}

	return &reservation, nil
}

func (r *Repository) FindByID(
	ctx context.Context,
	id int64,
) (*Reservation, error) {
	var reservation Reservation

	err := r.db.QueryRow(
		ctx,
		`
			SELECT id, user_id, spot_id, expires_at, cancelled_at, confirmed_at, created_at
			FROM reservations WHERE id = $1
		`,
		id,
	).Scan(
		&reservation.ID,
		&reservation.UserID,
		&reservation.SpotID,
		&reservation.ExpiresAt,
		&reservation.CancelledAt,
		&reservation.ConfirmedAt,
		&reservation.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &reservation, nil
}

func (r *Repository) FindByIDForUpdateTx(
	ctx context.Context,
	tx pgx.Tx,
	id int64,
) (*Reservation, error) {

	var reservation Reservation

	err := tx.QueryRow(
		ctx,
		`
		SELECT
			id,
			user_id,
			spot_id,
			status,
			expires_at
		FROM reservations
		WHERE id = $1
		FOR UPDATE
		`,
		id,
	).Scan(
		&reservation.ID,
		&reservation.UserID,
		&reservation.SpotID,
		&reservation.Status,
		&reservation.ExpiresAt,
	)

	if err != nil {
		return nil, err
	}

	return &reservation, nil
}

func (r *Repository) FindActiveByID(
	ctx context.Context,
	id int64,
) (*Reservation, error) {
	var reservation Reservation

	err := r.db.QueryRow(
		ctx,
		`
			SELECT id, user_id, spot_id, expires_at
			FROM reservations WHERE id = $1	
			AND status = 'active'
			AND expires_at > NOW()
		`,
		id,
	).Scan(
		&reservation.ID,
		&reservation.UserID,
		&reservation.SpotID,
		&reservation.ExpiresAt,
	)

	if err != nil {
		return nil, err
	}

	return &reservation, nil
}

func (r *Repository) Cancel(
	ctx context.Context,
	id int64,
) error {
	_, err := r.db.Exec(
		ctx,
		`
			UPDATE reservations SET status = 'cancelled', cancelled_at = NOW()
			WHERE id = $1
			AND status = 'active'
		`,
		id,
	)

	return err
}

func (r *Repository) ExpireTx(
	ctx context.Context,
	tx pgx.Tx,
	id int64,
) error {
	_, err := tx.Exec(
		ctx,
		`
			UPDATE reservations SET status = 'expired'
			WHERE id = $1
			AND status = 'active'
		`,
		id,
	)

	return err
}

func (r *Repository) ConfirmTx(
	ctx context.Context,
	tx pgx.Tx,
	id int64,
) error {
	tag, err := tx.Exec(
		ctx,
		`
			UPDATE reservations SET status = 'confirmed', confirmed_at = NOW()
			WHERE id = $1
			AND cancelled_at is NULL
			AND confirmed_at IS NULL
			AND expires_at > NOW()
			AND status = 'active'
		`,
		id,
	)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *Repository) ExpireReservations(
	ctx context.Context,
) (int64, error) {
	tag, err := r.db.Exec(
		ctx,
		`
		UPDATE reservations
		SET status = 'expired'
		WHERE status = 'active'
			AND expires_at < NOW()
		`,
	)

	if err != nil {
		return 0, err
	}

	return tag.RowsAffected(), nil
}
