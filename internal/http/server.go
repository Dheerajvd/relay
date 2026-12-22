package http

import (
	"net/http"

	"github.com/Dheerajvd/relay/internal/config"
	"github.com/Dheerajvd/relay/internal/http/handlers"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewServer(cfg config.Config, pool *pgxpool.Pool) *http.Server {
	health := handlers.HealthHandler{DB: pool}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", health.Live)
	mux.HandleFunc("GET /health/ready", health.Ready)
	return &http.Server{
		Addr: cfg.HTTPAddress, Handler: mux,
		ReadTimeout:  cfg.HTTPReadTimeout,
		WriteTimeout: cfg.HTTPWriteTimeout,
		IdleTimeout:  cfg.HTTPIdleTimeout,
	}
}
