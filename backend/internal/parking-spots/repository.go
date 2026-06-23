package parkingspots

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

var _ ParkingSpotRepository = (*Repository)(nil)

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}
func (r *Repository) CreateMany(ctx context.Context, spots []string) error {
	rows := make([][]any, 0, len(spots))

	for _, spot := range spots {
		rows = append(
			rows,
			[]any{spot},
		)
	}

	_, err := r.db.CopyFrom(
		ctx,
		pgx.Identifier{"parking_spots"},
		[]string{"spot_number"},
		pgx.CopyFromRows(rows),
	)

	return err
}

func (r *Repository) GetAll(ctx context.Context) ([]ParkingSpot, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, spot_number, is_active, created_at FROM parking_spots
		ORDER BY
			CASE WHEN spot_number ~ '^[0-9]+$' THEN spot_number::BIGINT END NULLS LAST,
			spot_number
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	spots := make([]ParkingSpot, 0)

	for rows.Next() {
		var spot ParkingSpot

		err := rows.Scan(
			&spot.ID,
			&spot.SpotNumber,
			&spot.IsActive,
			&spot.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		spots = append(spots, spot)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return spots, nil

}

func (r *Repository) GetMap(
	ctx context.Context,
	userID int64,
) ([]ParkingSpotResponse, error) {

	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			ps.id,
			ps.spot_number,

			r.id,
			r.user_id,
			r.expires_at,

			s.id,
			s.user_id,
			s.started_at,

			ps.is_active,
			ps.created_at

		FROM parking_spots ps

		LEFT JOIN reservations r
			ON r.spot_id = ps.id
			AND r.status = 'active'
			AND r.expires_at > NOW()

		LEFT JOIN parking_sessions s
			ON s.spot_id = ps.id
			AND s.ended_at IS NULL

		ORDER BY
			CASE WHEN ps.spot_number ~ '^[0-9]+$' THEN ps.spot_number::BIGINT END NULLS LAST,
			ps.spot_number
		`,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	spots := make(
		[]ParkingSpotResponse,
		0,
	)

	for rows.Next() {

		var (
			spot ParkingSpotResponse

			reservationID     *int64
			reservationUserID *int64
			expiresAt         *time.Time

			sessionID     *int64
			sessionUserID *int64
			startedAt     *time.Time

			isActive  bool
			createdAt time.Time
		)

		err := rows.Scan(
			&spot.ID,
			&spot.SpotNumber,

			&reservationID,
			&reservationUserID,
			&expiresAt,

			&sessionID,
			&sessionUserID,
			&startedAt,

			&isActive,
			&createdAt,
		)

		if err != nil {
			return nil, err
		}

		switch {

		case !isActive:
			spot.Status = "disabled"

		case sessionUserID != nil:
			spot.Status = "occupied"

		case reservationUserID != nil:
			spot.Status = "reserved"

		default:
			spot.Status = "available"
		}

		spot.IsActive = isActive
		spot.CreatedAt = createdAt

		if reservationUserID != nil {
			spot.ReservationID = reservationID

			spot.ReservedByMe =
				*reservationUserID == userID

			spot.ReservationExpiresAt =
				expiresAt
		}

		if sessionUserID != nil {
			spot.SessionID = sessionID

			spot.OccupiedByMe =
				*sessionUserID == userID

			spot.StartedAt =
				startedAt
		}

		spot.CanReserve =
			spot.Status == "available"

		spots = append(
			spots,
			spot,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return spots, nil
}

func (r *Repository) FindActiveByID(ctx context.Context, id int64) (*ParkingSpot, error) {
	var spot ParkingSpot

	err := r.db.QueryRow(
		ctx,
		`
			SELECT id
			FROM parking_spots WHERE id = $1
			AND is_active = TRUE	
		`,
		id,
	).Scan(
		&spot.ID,
	)

	if err != nil {
		return nil, err
	}

	return &spot, nil
}
