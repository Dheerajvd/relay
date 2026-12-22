package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Dheerajvd/relay/internal/config"
	"github.com/Dheerajvd/relay/internal/database"
	relayhttp "github.com/Dheerajvd/relay/internal/http"
	"github.com/Dheerajvd/relay/internal/platform/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	log    *slog.Logger
	db     *pgxpool.Pool
	server *http.Server
}

func New(ctx context.Context, cfg config.Config) (*App, error) {
	log := logger.New(cfg.Environment)
	db, err := database.Open(ctx, cfg.DatabaseURL, database.PoolConfig{
		MaxConns:          cfg.DBMaxConns,
		MinConns:          cfg.DBMinConns,
		MaxConnLifetime:   cfg.DBMaxConnLifetime,
		MaxConnIdleTime:   cfg.DBMaxConnIdleTime,
		HealthCheckPeriod: cfg.DBHealthCheckPeriod,
	})
	if err != nil {
		return nil, err
	}
	return &App{log: log, db: db, server: relayhttp.NewServer(cfg, db)}, nil
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		a.log.Info("HTTP server starting", "address", a.server.Addr)
		errCh <- a.server.ListenAndServe()
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func (a *App) Shutdown(ctx context.Context) error {
	if a.server == nil {
		return nil
	}
	err := a.server.Shutdown(ctx)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (a *App) Close() {
	if a.db != nil {
		a.db.Close()
		a.db = nil
	}
}
