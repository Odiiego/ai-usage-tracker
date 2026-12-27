package main

import (
	"ai-usage-tracker/api/internal/config"
	"ai-usage-tracker/api/internal/handler"
	"ai-usage-tracker/api/internal/repository"
	"ai-usage-tracker/api/internal/service"
	"context"
	"log/slog"
	"net/http"
	"os"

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

	logger.Info("servidor iniciado", "port", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, handler.Logging(logger, mux)); err != nil {
		logger.Error("servidor encerrado", "error", err)
		os.Exit(1)
	}
}
