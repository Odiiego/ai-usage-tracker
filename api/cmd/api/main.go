package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ai-usage-tracker/api/internal/config"
	"ai-usage-tracker/api/internal/handler"
	"ai-usage-tracker/api/internal/repository"
	"ai-usage-tracker/api/internal/server"
	"ai-usage-tracker/api/internal/service"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := config.Load()

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background())
	if err != nil {
		logger.Error("carregar configuração da AWS", "error", err)
		os.Exit(1)
	}

	client := dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = aws.String(cfg.DynamoEndpoint)
	})
	repo := repository.NewDynamo(client, cfg.TableName)

	mux := http.NewServeMux()
	events := service.NewEvents(repo)

	mux.HandleFunc("GET /health", handler.Health(repo, logger))
	mux.HandleFunc("POST /events", handler.CreateEvent(events, logger))
	mux.HandleFunc("GET /developers/{id}/events", handler.ListEvents(events, logger))
	mux.HandleFunc("GET /developers/{id}/summary", handler.GetSummary(events, logger))
	mux.HandleFunc("GET /developers/{id}/activity", handler.GetActivity(events, logger))

	listener, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		logger.Error("abrir a porta", "error", err)
		os.Exit(1)
	}
	srv := &http.Server{
		Handler:           handler.Logging(logger, mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// O Docker envia SIGTERM ao parar o container.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info("servidor iniciado", "port", cfg.Port)
	if err := server.Run(ctx, srv, listener, 8*time.Second); err != nil {
		logger.Error("falha no servidor", "error", err)
		os.Exit(1)
	}
	logger.Info("servidor encerrado")
}
