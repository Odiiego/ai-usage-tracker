package config

import "os"

type Config struct {
	Port           string
	DynamoEndpoint string
	TableName      string
}

func Load() Config {
	return Config{
		Port:           env("PORT", "8080"),
		DynamoEndpoint: env("DYNAMODB_ENDPOINT", "http://localhost:4566"),
		TableName:      env("TABLE_NAME", "usage_events"),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
