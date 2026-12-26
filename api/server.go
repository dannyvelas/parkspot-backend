package api

import (
	"context"
	"net/http"
	"time"

	"github.com/dannyvelas/parkspot-backend/app"
	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog/log"
)

type Server struct {
	*http.Server
	metricsServer *http.Server
}

func NewServer(c config.Config, app app.App) Server {
	router := newRouter(c, app)

	server := &http.Server{
		Addr:         ":" + c.HTTP.Port,
		Handler:      router,
		ReadTimeout:  c.HTTP.ReadTimeout,
		WriteTimeout: c.HTTP.WriteTimeout,
		IdleTimeout:  c.HTTP.IdleTimeout,
	}

	metricsRouter := http.NewServeMux()
	metricsRouter.Handle("/metrics", promhttp.Handler())
	metricsServer := &http.Server{
		Addr:    ":" + c.HTTP.MetricsPort,
		Handler: metricsRouter,
	}

	return Server{
		Server:        server,
		metricsServer: metricsServer,
	}
}

func newRouter(c config.Config, app app.App) (router *chi.Mux) {
	router = chi.NewRouter()

	// middlewares
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   c.HTTP.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowCredentials: true,
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		MaxAge:           300,
	}))
	router.Use(metricsMiddleware)
	router.Use(loggerMiddleware)

	// handlers
	authMiddleware := newAuthMiddleware(app.JWTService)
	authHandler := newAuthHandler(c.HTTP, app.AuthService)
	residentHandler := newResidentHandler(app.ResidentService)
	visitorHandler := newVisitorHandler(app.VisitorService)
	carHandler := newCarHandler(app.CarService)
	permitHandler := newPermitHandler(app.PermitService)
	healthHandler := newHealthHandler(app.Database)

	// index
	router.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, r, http.StatusOK, "hello world")
	}))

	// deployment health check
	router.Get("/up", healthHandler.up())

	// api
	router.Route("/api", func(r chi.Router) {
		r.Group(func(anyoneRouter chi.Router) {
			anyoneRouter.Post("/login", authHandler.login())
			anyoneRouter.Post("/logout", authHandler.logout())
			anyoneRouter.Post("/refresh-tokens", authHandler.refreshTokens()) // needs to be here instead of authedRouter. this is because authedRouter checks access tokens and an access token might be expired when this is called
			anyoneRouter.Post("/password-reset-email", authHandler.sendResetPasswordEmail())
			anyoneRouter.Post("/password-reset", authHandler.resetPassword())
		})

		// every route below just needs a valid access token: what the resulting
		// actor may actually do is decided in one place, authz/authz.go, which
		// the handlers' services consult.
		r.Group(func(authedRouter chi.Router) {
			authedRouter.Use(authMiddleware.authenticate)

			authedRouter.Put("/user/password", authHandler.changePassword())
			authedRouter.Get("/hello", sayHello())

			authedRouter.Get("/residents", residentHandler.getAll())
			authedRouter.Get("/resident/{id}", residentHandler.getOne())
			authedRouter.Post("/resident", residentHandler.create())
			authedRouter.Put("/resident", residentHandler.edit())
			authedRouter.Delete("/resident/{id}", residentHandler.deleteOne())

			authedRouter.Get("/permits/all", permitHandler.get(models.AnyStatus))
			authedRouter.Get("/permits/active", permitHandler.get(models.ActiveStatus))
			authedRouter.Get("/permits/exceptions", permitHandler.get(models.ExceptionStatus))
			authedRouter.Get("/permits/expired", permitHandler.get(models.ExpiredStatus))
			authedRouter.Get("/permit/{id:[0-9]+}", permitHandler.getOne())
			authedRouter.Post("/permit", permitHandler.create())
			authedRouter.Put("/permit", permitHandler.edit())
			authedRouter.Delete("/permit/{id:[0-9]+}", permitHandler.deleteOne())

			authedRouter.Get("/visitors/active", visitorHandler.get(models.ActiveStatus))
			authedRouter.Post("/visitor", visitorHandler.create())
			authedRouter.Delete("/visitor/{id}", visitorHandler.deleteOne())

			authedRouter.Get("/cars", carHandler.get())
			authedRouter.Get("/car/{id}", carHandler.getOne())
			authedRouter.Get("/resident/{id}/cars", carHandler.getOfResident())
			authedRouter.Post("/car", carHandler.create())
			authedRouter.Put("/car", carHandler.edit())
			authedRouter.Delete("/car/{id}", carHandler.deleteOne())
		})
	})

	return
}

func (s Server) Start(errChannel chan<- error) {
	log.Info().Msgf("Server started on: %s", s.Addr)
	errChannel <- s.ListenAndServe()
}

func (s Server) StartMetrics(errChannel chan<- error) {
	log.Info().Msgf("Metrics server started on: %s", s.metricsServer.Addr)
	errChannel <- s.metricsServer.ListenAndServe()
}

func (s Server) ShutdownGracefully(timeout time.Duration) {
	log.Info().Msg("Gracefully shutting down...")

	gracefullCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := s.Shutdown(gracefullCtx); err != nil {
		log.Error().Msgf("Error shutting down the server: %v", err)
	} else {
		log.Info().Msg("HttpServer gracefully shut down")
	}

	if err := s.metricsServer.Shutdown(gracefullCtx); err != nil {
		log.Error().Msgf("Error shutting down the metrics server: %v", err)
	} else {
		log.Info().Msg("Metrics server gracefully shut down")
	}
}
