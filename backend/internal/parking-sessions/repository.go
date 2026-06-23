package parkingsessions

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

var _ ParkingSessionRepository = (*Repository)(nil)

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(
	ctx context.Context,
	userID int64,
	spotID int64,
	reservationID int64,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		INSERT INTO parking_sessions (
			user_id,
			spot_id,
			reservation_id
		)
		VALUES ($1, $2, $3)
		`,
		userID,
		spotID,
		reservationID,
	)

	return err
}

func (r *Repository) FindActiveByUserID(
	ctx context.Context,
	userID int64,
) (*ParkingSession, error) {

	var session ParkingSession

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			user_id,
			spot_id,
			reservation_id,
			started_at
		FROM parking_sessions
		WHERE user_id = $1
			AND ended_at IS NULL
		`,
		userID,
	).Scan(
		&session.ID,
		&session.UserID,
		&session.SpotID,
		&session.ReservationID,
		&session.StartedAt,
	)

	if err != nil {
		return nil, err
	}

	return &session, nil
}

func (r *Repository) End(
	ctx context.Context,
	id int64,
) error {

	tag, err := r.db.Exec(
		ctx,
		`
		UPDATE parking_sessions
		SET ended_at = NOW()
		WHERE id = $1
			AND ended_at IS NULL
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

func (r *Repository) CreateTx(ctx context.Context, tx pgx.Tx, userID int64, spotID int64, reservationID int64) error {
	_, err := tx.Exec(
		ctx,
		`
		INSERT INTO parking_sessions (
			user_id,
			spot_id,
			reservation_id
		)
		VALUES ($1, $2, $3)
		`,
		userID,
		spotID,
		reservationID,
	)

	return err
}
