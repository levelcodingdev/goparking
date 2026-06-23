package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/levelcodingdev/goparking/internal/config"
	"github.com/levelcodingdev/goparking/internal/refresh"
	"github.com/levelcodingdev/goparking/internal/users"
)

type UserRepository interface {
	Create(ctx context.Context, email string, passwordHash string, role users.Role) error
	FindByEmail(ctx context.Context, email string) (*users.User, error)
	FindById(ctx context.Context, userID int64) (*users.User, error)
}

type RefreshRepository interface {
	Create(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error
	FindByHash(ctx context.Context, tokenHash string) (*refresh.RefreshToken, error)
	Revoke(ctx context.Context, tokenHash string) error
}

type Service struct {
	users   UserRepository
	refresh RefreshRepository
	jwt     *JWTService
	cfg     config.Config
}

func NewService(
	users UserRepository,
	refresh RefreshRepository,
	jwt *JWTService,
	cfg config.Config,
) *Service {
	return &Service{
		users:   users,
		refresh: refresh,
		jwt:     jwt,
		cfg:     cfg,
	}
}

func (s *Service) Register(
	ctx context.Context,
	email string,
	password string,
) error {
	email = strings.ToLower(
		strings.TrimSpace(email),
	)

	hash, err := HashPassword(password)
	if err != nil {
		return err
	}

	return s.users.Create(
		ctx,
		email,
		hash,
		users.UserRole,
	)
}

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (*LoginResponse, string, error) {
	user, err := s.users.FindByEmail(
		ctx,
		strings.ToLower(email),
	)

	if err != nil {
		return nil, "", err
	}

	// verify password
	if !VerifyPassword(
		password,
		user.PasswordHash,
	) {
		return nil, "", errors.New("invalid credentials")
	}

	accessToken, err := s.jwt.Generate(
		user.ID,
		string(user.Role),
	)

	if err != nil {
		return nil, "", err
	}

	// we create a refresh token
	refreshToken, err := generateRefreshToken()
	if err != nil {
		return nil, "", err
	}

	// we save it in database
	err = s.refresh.Create(
		ctx,
		user.ID,
		hashToken(refreshToken),
		time.Now().Add(
			s.cfg.RefreshTokenTTL,
		),
	)

	if err != nil {
		return nil, "", err
	}

	return &LoginResponse{
		AccessToken: accessToken,
	}, refreshToken, nil
}

// TODO: This can be improved to use a rotate function to revoke and create
// using transactions, if server goes down on revoke, then create is not being
// called and users gets logged out
func (s *Service) Refresh(
	ctx context.Context,
	refreshToken string,
) (*LoginResponse, string, error) {
	hash := hashToken(refreshToken)

	// find refresh token
	storedToken, err := s.refresh.FindByHash(ctx, hash)

	if err != nil {
		return nil, "", errors.New("invalid refresh token")
	}

	// check expiration
	if time.Now().After(storedToken.ExpiresAt) {
		return nil, "", errors.New("refresh token expired")
	}

	// load user
	user, err := s.users.FindById(ctx, storedToken.UserID)

	if err != nil {
		return nil, "", errors.New("user not found")
	}

	// create new access token
	accessToken, err := s.jwt.Generate(
		user.ID,
		string(user.Role),
	)

	if err != nil {
		return nil, "", err
	}

	// create new refresh token
	newRefreshToken, err := generateRefreshToken()

	if err != nil {
		return nil, "", err
	}

	// Revoke old refresh token
	err = s.refresh.Revoke(
		ctx,
		hash,
	)

	if err != nil {
		return nil, "", err
	}

	// Store new refresh token
	err = s.refresh.Create(
		ctx,
		user.ID,
		hashToken(newRefreshToken),
		time.Now().Add(
			s.cfg.RefreshTokenTTL,
		),
	)

	if err != nil {
		return nil, "", err
	}

	return &LoginResponse{
		AccessToken: accessToken,
	}, newRefreshToken, nil
}

func (s *Service) Logout(
	ctx context.Context,
	refreshToken string,
) error {
	hash := hashToken(refreshToken)

	return s.refresh.Revoke(ctx, hash)
}

func generateRefreshToken() (string, error) {
	b := make([]byte, 32)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
