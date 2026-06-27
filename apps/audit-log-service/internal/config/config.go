// Package config loads audit-log-service configuration from the environment.
package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/vtuanjsorg/monorepo/libs/go/logger"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Kafka    KafkaConfig
	Log      LogConfig

	// SecretService gates the CreateAuditLogs RPC. Callers present it in the
	// "secret-key" header. Empty disables the RPC (every call is rejected).
	SecretService string

	OTLPEnabled  bool
	OTLPEndpoint string
	MetricsPort  string
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	URL string
}

type KafkaConfig struct {
	// Brokers is empty when Kafka is not configured; the consumer is disabled.
	Brokers []string
	// GroupID is the consumer group for the audit subscription.
	GroupID string
}

type LogConfig struct {
	Persistence bool
	Dir         string
	PrintLevel  logger.Level
	FileLevel   logger.Level
	Color       bool
}

func Load() (*Config, error) {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", "4002"),
		},
		Database: DatabaseConfig{
			URL: os.Getenv("DATABASE_URL"),
		},
		Kafka: KafkaConfig{
			Brokers: splitCSV(os.Getenv("KAFKA_BROKERS")),
			GroupID: getEnv("KAFKA_GROUP_ID", "audit-log-consumer"),
		},
		Log: LogConfig{
			Persistence: parseBool(os.Getenv("LOG_PERSISTENCE")),
			Dir:         os.Getenv("LOG_DIR"),
			PrintLevel:  logger.ParseLevel(os.Getenv("LOG_PRINT_LEVEL"), logger.LevelWarn),
			FileLevel:   logger.ParseLevel(os.Getenv("LOG_FILE_LEVEL"), logger.LevelInfo),
			Color:       parseBool(os.Getenv("LOG_COLOR")),
		},
		SecretService: os.Getenv("SECRET_SERVICE"),
		OTLPEnabled:   parseBool(os.Getenv("OTLP_ENABLED")),
		OTLPEndpoint:  os.Getenv("OTLP_ENDPOINT"),
		MetricsPort:   getEnv("METRICS_PORT", ":9002"),
	}, nil
}

func parseBool(v string) bool {
	b, _ := strconv.ParseBool(v)
	return b
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// splitCSV parses a comma-separated list, trimming spaces and dropping empties.
// An empty input yields a nil slice.
func splitCSV(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
