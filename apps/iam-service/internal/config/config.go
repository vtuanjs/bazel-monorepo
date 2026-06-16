package config

import (
	"os"
	"strings"
)

type Config struct {
	Server        ServerConfig
	Database      DatabaseConfig
	JWT           JWTConfig
	Kafka         KafkaConfig
	SecretWeb     string
	SecretService string
	OTLPEndpoint  string
	MetricsPort   string
}

type KafkaConfig struct {
	// Brokers is empty when Kafka is not configured; event publishing is disabled.
	Brokers []string
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	URL string
}

type JWTConfig struct {
	Secret     string
	AccessTTL  string
	RefreshTTL string
}

func Load() (*Config, error) {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8083"),
		},
		Database: DatabaseConfig{
			URL: os.Getenv("DATABASE_URL"),
		},
		JWT: JWTConfig{
			Secret:     os.Getenv("JWT_SECRET"),
			AccessTTL:  getEnv("JWT_ACCESS_TTL", "15m"),
			RefreshTTL: getEnv("JWT_REFRESH_TTL", "7d"),
		},
		Kafka: KafkaConfig{
			Brokers: splitCSV(os.Getenv("KAFKA_BROKERS")),
		},
		SecretWeb:     os.Getenv("SECRET_WEB"),
		SecretService: os.Getenv("SECRET_SERVICE"),
		OTLPEndpoint:  os.Getenv("OTLP_ENDPOINT"),
		MetricsPort:   getEnv("METRICS_PORT", ":9093"),
	}, nil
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
