package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/urfave/cli/v3"
	"github.com/yannamsellem/policy-document-service/internal/application"
	infraDB "github.com/yannamsellem/policy-document-service/internal/infrastructure/db"
	"github.com/yannamsellem/policy-document-service/internal/infrastructure/messaging"
	infraHttp "github.com/yannamsellem/policy-document-service/internal/interface/http"
	"github.com/yannamsellem/policy-document-service/internal/interface/http/middleware"
	"gorm.io/gorm"
)

func main() {
	// Initialize global structured logger
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	flags := make([]cli.Flag, 0)
	flags = append(flags, DBFlags()...)
	flags = append(flags, AMQPFlags()...)

	app := &cli.Command{
		Name:           "policy-document-service",
		Usage:          "CLI tool to run the Policy Document Service server or worker",
		DefaultCommand: "server",
		Flags:          flags,
		Commands: []*cli.Command{
			&cli.Command{
				Name:           "server",
				Usage:          "Server-related commands",
				DefaultCommand: "run",
				Commands: []*cli.Command{
					{
						Name:  "run",
						Usage: "Start the HTTP API server",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:    "address",
								Usage:   "Address to listen on",
								Value:   ":8080",
								Sources: cli.EnvVars("ADDRESS"),
							},
						},
						Action: func(ctx context.Context, cmd *cli.Command) error {
							db, err := InitDB(cmd)
							if err != nil {
								return err
							}

							amqp, err := InitAMQP(cmd)
							if err != nil {
								return err
							}

							defer amqp.Close()

							address := cmd.String("address")
							return runServer(ctx, db, amqp, address)
						},
					},
				},
			},
			&cli.Command{
				Name:           "worker",
				Usage:          "Worker-related commands",
				DefaultCommand: "start",
				Commands: []*cli.Command{
					{
						Name:  "start",
						Usage: "Start the RabbitMQ worker",
						Action: func(ctx context.Context, cmd *cli.Command) error {

							db, err := InitDB(cmd)
							if err != nil {
								return err
							}

							amqp, err := InitAMQP(cmd)
							if err != nil {
								return err
							}

							defer amqp.Close()

							return runWorker(ctx, db, amqp)
						},
					},
				},
			},
		},
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		slog.Error("Execution failed", "error", err)
		os.Exit(1)
	}

}

func runServer(ctx context.Context, db *gorm.DB, amqp *messaging.RabbitMQEventBus, address string) error {
	slog.Info("Starting Policy Document Service HTTP Server")

	repo := infraDB.NewGormPolicyRepository(db)
	idempotencyStore := infraDB.NewGormIdempotencyStore(db)

	service := application.NewCreatePolicyService(amqp, repo)
	handler := infraHttp.NewPolicyHandler(service)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// Apply Idempotency Middleware
	var rootHandler http.Handler = mux
	rootHandler = middleware.IdempotencyMiddleware(idempotencyStore)(rootHandler)

	server := &http.Server{
		Addr:    address,
		Handler: rootHandler,
	}

	// Graceful shutdown channel
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		slog.Info("HTTP Server is listening", "address", address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("HTTP server failed", "error", err)
			os.Exit(1)
		}
	}()

	select {
	case <-stop:
		slog.Info("Shutting down HTTP server gracefully...")
	case <-ctx.Done():
		slog.Info("Context cancelled, shutting down HTTP server gracefully...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server shutdown failed: %w", err)
	}

	slog.Info("Server exited cleanly")
	return nil
}

func runWorker(ctx context.Context, db *gorm.DB, amqp *messaging.RabbitMQEventBus) error {
	slog.Info("Starting RabbitMQ Worker")

	repo := infraDB.NewGormPolicyRepository(db)
	service := application.NewConsumePolicyService(amqp, repo)

	if err := service.Execute(ctx); err != nil {
		return fmt.Errorf("worker execution stopped with error: %w", err)
	}

	slog.Info("Worker exited cleanly")
	return nil
}
