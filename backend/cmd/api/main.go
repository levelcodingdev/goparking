package main

import (
	"context"
	"log"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/levelcodingdev/goparking/internal/app"
	"github.com/levelcodingdev/goparking/internal/config"
	"github.com/levelcodingdev/goparking/internal/database"
	"github.com/levelcodingdev/goparking/internal/refresh"
	"github.com/levelcodingdev/goparking/internal/reservations"
	"github.com/levelcodingdev/goparking/internal/routes"
	"github.com/levelcodingdev/goparking/internal/workers"
)

func main() {
	// use context so we can signal cancellation to end request if for example the client
	// is no longer available so we can free the resources used or whatever
	ctx := context.Background()

	_ = godotenv.Load()

	// load config
	config := config.Load()

	// create database pool
	pool, err := database.NewPool(
		ctx,
		config.DatabaseURL,
	)

	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close() // we defer the close of the pool to the actual end of this main function code run

	app := app.NewApplication(pool, config)
	_ = app

	reservationsRepo := reservations.NewRepository(app.DB)
	refreshRepo := refresh.NewRepository(app.DB)

	// our worker ( runs in the background using a go routine ) to expire reservations
	// that are expired
	expiryWorker := workers.NewReservationExpiryWorker(reservationsRepo)
	go expiryWorker.Start(ctx)

	refreshCleanupWorker := workers.NewRefreshTokenCleanupWorker(refreshRepo)
	go refreshCleanupWorker.Start(ctx)

	router := routes.Register(app)

	log.Println("API listening on", config.Addr())
	log.Fatal(http.ListenAndServe(config.Addr(), router))
}
