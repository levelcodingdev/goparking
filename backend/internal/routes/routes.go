package routes

import (
	"net/http"

	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
	"github.com/levelcodingdev/goparking/internal/app"
	"github.com/levelcodingdev/goparking/internal/auth"
	"github.com/levelcodingdev/goparking/internal/middleware"
	parkingsessions "github.com/levelcodingdev/goparking/internal/parking-sessions"
	parkingspots "github.com/levelcodingdev/goparking/internal/parking-spots"
	"github.com/levelcodingdev/goparking/internal/refresh"
	"github.com/levelcodingdev/goparking/internal/reservations"
	"github.com/levelcodingdev/goparking/internal/users"
)

func Register(app *app.Application) http.Handler {
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			app.Config.FrontendOrigin,
		},
		AllowedMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
		},
		AllowedHeaders: []string{
			"Accept",
			"Authorization",
			"Content-Type",
		},
		AllowCredentials: true,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// all auth stuff
	jwtSevice := auth.NewJWTService(app.Config.JWTSecret, app.Config.AccessTokenTTL)
	userRepo := users.NewRepository(app.DB)
	refreshRepo := refresh.NewRepository(app.DB)
	authService := auth.NewService(userRepo, refreshRepo, jwtSevice, app.Config)
	authHandler := auth.NewHandler(authService, app.Config.CookieSecure)

	// parking spots
	parkingSpotsRepo := parkingspots.NewRepository(app.DB)
	parkingSpotsService := parkingspots.NewService(parkingSpotsRepo, app.Config)
	parkingSpotsHandler := parkingspots.NewHandler(parkingSpotsService)

	// reservations
	reservationsRepo := reservations.NewRepository(app.DB)
	parkingSessionsRepo := parkingsessions.NewRepository(app.DB)
	reservationsService := reservations.NewService(
		reservationsRepo,
		parkingSpotsRepo,
		parkingSessionsRepo,
		app.Config,
		app.DB,
	)
	reservationsHandler := reservations.NewHandler(reservationsService)

	// parking sessions
	parkingSessionsRepo = parkingsessions.NewRepository(app.DB)
	parkingSessionsService := parkingsessions.NewService(parkingSessionsRepo, app.Config)
	parkingSessionsHandler := parkingsessions.NewHandler(parkingSessionsService)

	// users
	usersService := users.NewService(userRepo, app.Config)
	usersHandler := users.NewHandler(usersService)

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
		r.Post("/refresh", authHandler.Refresh)
		r.Post("/logout", authHandler.Logout)
	})

	r.Route("/parking-spots", func(r chi.Router) {
		r.Use(auth.Middleware(app.Config.JWTSecret))
		r.Get("/", parkingSpotsHandler.GetParkingSpots)
	})

	r.Route("/reservations", func(r chi.Router) {
		r.Use(auth.Middleware(app.Config.JWTSecret))
		r.Post("/create", reservationsHandler.Create)
		r.Post("/{id}/confirm", reservationsHandler.Confirm)
		r.Post("/{id}/cancel", reservationsHandler.Cancel)
	})

	r.Route("/parking", func(r chi.Router) {
		r.Use(auth.Middleware(app.Config.JWTSecret))

		r.Post("/end", parkingSessionsHandler.End)
	})

	r.Route("/users", func(r chi.Router) {
		r.Use(auth.Middleware(app.Config.JWTSecret))
		r.Use(middleware.AdminOnly)

		r.Get("/", usersHandler.GetAll)
	})

	return r
}
