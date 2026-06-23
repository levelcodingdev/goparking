package users

import (
	"context"

	"github.com/levelcodingdev/goparking/internal/config"
)

type UserRepository interface {
	GetAll(ctx context.Context) ([]User, error)
}

type Service struct {
	users UserRepository
	cfg   config.Config
}

func NewService(users UserRepository, cfg config.Config) *Service {
	return &Service{
		users: users,
		cfg:   cfg,
	}
}

func (s *Service) GetAll(ctx context.Context) ([]User, error) {
	return s.users.GetAll(ctx)
}
