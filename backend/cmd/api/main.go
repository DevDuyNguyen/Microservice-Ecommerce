// Command api is the HTTP entry point. main is the composition root: it is the
// only place that knows every concrete adapter and wires them to the core.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notification-service/internal/adapter/in/httpapi"
	"notification-service/internal/adapter/out/postgres"
	"notification-service/internal/adapter/out/rabbitmq"
	"notification-service/internal/adapter/out/resilience"
	"notification-service/internal/config"
	"notification-service/internal/core/domain"
	"notification-service/internal/core/service"
	"notification-service/internal/platform/broker"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// --- outbound infrastructure ---
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return err
	}

	conn, err := broker.Dial(ctx, cfg.AMQPURL, log)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := broker.DeclareTopology(conn, domain.Channels(), cfg.RetryDelay); err != nil {
		return err
	}

	// --- adapters out ---
	repo := postgres.NewRepository(pool)
	publisher, err := rabbitmq.NewPublisher(conn)
	if err != nil {
		return err
	}
	breakerCfg := resilience.BreakerConfig{
		FailureThreshold:    cfg.CBFailureThreshold,
		OpenTimeout:         cfg.CBOpenTimeout,
		HalfOpenMaxRequests: cfg.CBHalfOpenMaxRequests,
	}
	safePublisher := resilience.NewPublisherBreaker(publisher,
		resilience.NewBreaker("rabbitmq-publisher", breakerCfg, log))

	// --- core ---
	svc := service.NewNotificationService(repo, safePublisher)

	// --- adapter in ---
	handler := httpapi.NewHandler(svc, log,
		httpapi.HealthCheck{Name: "postgres", Check: pool.Ping},
		httpapi.HealthCheck{Name: "rabbitmq", Check: func(context.Context) error {
			if conn.IsClosed() {
				return errors.New("connection closed")
			}
			return nil
		}},
	)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler.Routes(cfg.CORSOrigin),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("api listening", "addr", cfg.HTTPAddr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down api")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
