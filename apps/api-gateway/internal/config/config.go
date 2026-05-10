package config

import "os"

type Config struct {
	Env          string
	LogLevel     string
	Port         string
	DatabaseURL  string
	IdentityURL  string
	PaymentsURL  string
	OTLPEndpoint string
	MetricsPort  string
}

func Load() (*Config, error) {
	return &Config{
		Env:          getEnv("ENV", "local"),
		LogLevel:     getEnv("LOG_LEVEL", "info"),
		Port:         getEnv("PORT", "8080"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		IdentityURL:  os.Getenv("IDENTITY_URL"),
		PaymentsURL:  os.Getenv("PAYMENTS_URL"),
		OTLPEndpoint: os.Getenv("OTLP_ENDPOINT"),
		MetricsPort:  getEnv("METRICS_PORT", ":9090"),
	}, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
