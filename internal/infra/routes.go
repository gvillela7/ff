package infra

import (
	config "github.com/gvillela7/fretefacil/configs"
	"github.com/gvillela7/fretefacil/internal/infra/database"
	"github.com/gvillela7/fretefacil/internal/util"
	"github.com/gvillela7/fretefacil/internal/wire"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	httprateredis "github.com/go-chi/httprate-redis"
)

func RegisterRoutes() {
	err := config.Load(".")
	if err != nil {
		util.Log(true, false, "error", "failed to initialize environment variables:", "error", err)
		panic(err)
	}
	cfg := config.GetAPIConfig()
	cfgRedis := config.GetDBRedis()

	db, err := database.NewDatabase()
	if err != nil {
		util.Log(true, false, "error", "failed to initialize database:", "error", err)
		panic(err)
	}

	quoteController := wire.NewQuoteController(db)
	metricsController := wire.NewMetricsController(db)

	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-Access-Service"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(httprate.Limit(
		10,
		10*time.Second,
		httprate.WithKeyFuncs(httprate.KeyByIP, httprate.KeyByEndpoint),
		httprateredis.WithRedisLimitCounter(&httprateredis.Config{
			Host: cfgRedis.Host, Port: cfgRedis.Port,
		}),
	))

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/quote", quoteController.Create)
		r.Get("/metrics", metricsController.GetMetrics)
	})

	util.Log(true, false, "info", "Server running on", "Port", cfg.Port)

	http.ListenAndServe(cfg.Port, r)
}
