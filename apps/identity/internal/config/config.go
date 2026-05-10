package config

import "os"

type Config struct {
	Env          string
	LogLevel     string
	Port         string
	AutoMigrate  bool
	DatabaseURL  string
	OTLPEndpoint string
	MetricsPort  string
}

func Load() (*Config, error) {
	return &Config{
		Env:          getEnv("ENV", "local"),
		LogLevel:     getEnv("LOG_LEVEL", "info"),
		Port:         getEnv("PORT", "8081"),
		AutoMigrate:  os.Getenv("AUTO_MIGRATE") == "true",
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		OTLPEndpoint: os.Getenv("OTLP_ENDPOINT"),
		MetricsPort:  getEnv("METRICS_PORT", ":9091"),
	}, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
