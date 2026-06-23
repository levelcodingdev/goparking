package users

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

var _ UserRepository = (*Repository)(nil)

func NewRepository(
	db *pgxpool.Pool,
) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(
	ctx context.Context,
	email string,
	passwordHash string,
	role Role,
) error {
	_, err := r.db.Exec(
		ctx,
		`INSERT INTO users(
			email,
			password_hash,
			role
		) VALUES ($1, $2, $3)`,
		email, passwordHash, role,
	)

	return err
}

func (r *Repository) FindByEmail(
	ctx context.Context,
	email string,
) (*User, error) {
	var user User

	err := r.db.QueryRow(
		ctx,
		`
			SELECT id,email,password_hash,role
			FROM users WHERE email = $1
		`,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *Repository) FindById(
	ctx context.Context,
	userID int64,
) (*User, error) {
	var user User

	err := r.db.QueryRow(
		ctx,
		`
			SELECT id,email,password_hash
			FROM users WHERE id = $1
		`,
		userID,
	).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *Repository) GetAll(
	ctx context.Context,
) ([]User, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, email, created_at FROM users
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	users := make([]User, 0)

	for rows.Next() {
		var user User

		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
