package app

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/levelcodingdev/goparking/internal/config"
)

type Application struct {
	DB     *pgxpool.Pool
	Config config.Config
}

func NewApplication(db *pgxpool.Pool, config config.Config) *Application {
	return &Application{
		DB:     db,
		Config: config,
	}
}
