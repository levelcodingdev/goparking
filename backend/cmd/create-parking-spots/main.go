package main

import (
	"context"
	"flag"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/levelcodingdev/goparking/internal/config"
	"github.com/levelcodingdev/goparking/internal/database"
	parkingspots "github.com/levelcodingdev/goparking/internal/parking-spots"
)

func main() {
	_ = godotenv.Load()

	count := flag.Int("count", 0, "parking spots count")

	flag.Parse()

	if *count <= 0 {
		log.Fatal("Please provide a number greater than 0")
	}

	cfg := config.Load()
	ctx := context.Background()

	db, err := database.NewPool(ctx, cfg.DatabaseURL)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	parkingSpotsRepo := parkingspots.NewRepository(db)
	parkingSpotsService := parkingspots.NewService(parkingSpotsRepo, cfg)

	err = truncateParkingData(ctx, db)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Parking sessions, reservations, and parking spots have been cleared")

	err = parkingSpotsService.CreateSpots(ctx, *count)

	if err != nil {
		log.Fatal(err)
	}

	log.Printf("There have been generated %d parking spots", *count)

}

func truncateParkingData(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(
		ctx,
		`
		TRUNCATE TABLE
			parking_sessions,
			reservations,
			parking_spots
		RESTART IDENTITY
		`,
	)

	return err
}
