// Command worker consumes delivery jobs from RabbitMQ and sends notifications.
// main is the composition root for the worker side.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"notification-service/internal/adapter/in/amqpconsumer"
	"notification-service/internal/adapter/out/postgres"
	"notification-service/internal/adapter/out/resilience"
	"notification-service/internal/adapter/out/sender"
	"notification-service/internal/config"
	"notification-service/internal/core/domain"
	"notification-service/internal/core/port/out"
	"notification-service/internal/core/service"
	"notification-service/internal/platform/broker"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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

	// --- adapters out: each sender gets its own breaker, so a broken SMS
	// provider does not stop emails ---
	breakerCfg := resilience.BreakerConfig{
		FailureThreshold:    cfg.CBFailureThreshold,
		OpenTimeout:         cfg.CBOpenTimeout,
		HalfOpenMaxRequests: cfg.CBHalfOpenMaxRequests,
	}
	senderOpts := sender.Options{FailRate: cfg.SenderFailRate, Latency: cfg.SenderLatency}
	senders := []out.Sender{
		resilience.NewSenderBreaker(sender.NewEmail(senderOpts, log),
			resilience.NewBreaker("email-sender", breakerCfg, log)),
		resilience.NewSenderBreaker(sender.NewSMS(senderOpts, log),
			resilience.NewBreaker("sms-sender", breakerCfg, log)),
	}
	repo := postgres.NewRepository(pool)

	// --- core ---
	delivery := service.NewDeliveryService(repo, senders, cfg.MaxAttempts, log)

	// --- adapter in ---
	consumer := amqpconsumer.New(conn, delivery, amqpconsumer.Options{
		Channels:    domain.Channels(),
		Concurrency: cfg.WorkerConcurrency,
		RetryDelay:  cfg.RetryDelay,
	}, log)

	log.Info("worker started", "max_attempts", cfg.MaxAttempts, "retry_delay", cfg.RetryDelay,
		"sender_fail_rate", cfg.SenderFailRate)
	return consumer.Run(ctx)
}
