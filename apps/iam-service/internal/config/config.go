package config

import "os"

type Config struct {
	Server        ServerConfig
	Database      DatabaseConfig
	JWT           JWTConfig
	SecretWeb     string
	SecretService string
	OTLPEndpoint  string
	MetricsPort   string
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
