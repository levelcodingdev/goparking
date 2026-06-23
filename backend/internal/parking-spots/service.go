package parkingspots

import (
	"context"
	"strconv"

	"github.com/levelcodingdev/goparking/internal/config"
)

type ParkingSpotRepository interface {
	CreateMany(ctx context.Context, spots []string) error
	GetMap(ctx context.Context, userID int64) ([]ParkingSpotResponse, error)
}

type Service struct {
	parkingSpots ParkingSpotRepository
	cfg          config.Config
}

func NewService(parkingSpots ParkingSpotRepository, cfg config.Config) *Service {
	return &Service{
		parkingSpots: parkingSpots,
		cfg:          cfg,
	}
}

func (s *Service) CreateSpots(
	ctx context.Context,
	count int,
) error {
	// generate the parking spots
	spots := make([]string, 0, count)

	for i := 1; i <= count; i++ {
		spots = append(spots, strconv.Itoa(i))
	}

	return s.parkingSpots.CreateMany(ctx, spots)
}

func (s *Service) GetParkingSpots(ctx context.Context, userID int64) ([]ParkingSpotResponse, error) {
	return s.parkingSpots.GetMap(ctx, userID)
}
