package config

import (
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/vtuanjsorg/monorepo/libs/go/logger"
)

type Config struct {
	Server        ServerConfig
	Database      DatabaseConfig
	JWT           JWTConfig
	Kafka         KafkaConfig
	Log           LogConfig
	SecretWeb     string
	SecretService string
	OTLPEnabled   bool
	OTLPEndpoint  string
	MetricsPort   string
}

type LogConfig struct {
	// Persistence, when true, also writes logs to a rotating file under Dir.
	Persistence bool
	Dir         string
	// PrintLevel gates stdout; FileLevel gates the rotating file. They are
	// independent so the console can stay quiet (WARN) while the file keeps INFO.
	PrintLevel logger.Level
	FileLevel  logger.Level
	// Color enables human-readable ANSI-coloured stdout (only when stdout is a
	// terminal). The rotating file always stays JSON.
	Color bool
}

type KafkaConfig struct {
	// Brokers is empty when Kafka is not configured; event publishing is disabled.
	Brokers []string
}

type ServerConfig struct {
	Port string
	// AllowedOrigins is the CORS allow-list. Cookie-based auth needs credentialed
	// requests, which forbid the "*" wildcard, so concrete web origins are
	// required. Empty falls back to the local dev web origins.
	AllowedOrigins []string
	// RefreshCookieSameSite is the SameSite mode for the refresh-token cookie.
	// Use "lax" (default) when web and API share a registrable domain — it still
	// rides the refresh fetch and resists CSRF. Set "none" only for a cross-site
	// deployment (different registrable domains), which also requires Secure.
	RefreshCookieSameSite http.SameSite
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
			Port:                  getEnv("PORT", "4000"),
			AllowedOrigins:        corsOrigins(os.Getenv("CORS_ALLOWED_ORIGINS")),
			RefreshCookieSameSite: parseSameSite(os.Getenv("REFRESH_COOKIE_SAMESITE")),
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
		Log: LogConfig{
			Persistence: parseBool(os.Getenv("LOG_PERSISTENCE")),
			Dir:         os.Getenv("LOG_DIR"),
			PrintLevel:  logger.ParseLevel(os.Getenv("LOG_PRINT_LEVEL"), logger.LevelWarn),
			FileLevel:   logger.ParseLevel(os.Getenv("LOG_FILE_LEVEL"), logger.LevelInfo),
			Color:       parseBool(os.Getenv("LOG_COLOR")),
		},
		SecretWeb:     os.Getenv("SECRET_WEB"),
		SecretService: os.Getenv("SECRET_SERVICE"),
		OTLPEnabled:   parseBool(os.Getenv("OTLP_ENABLED")),
		OTLPEndpoint:  os.Getenv("OTLP_ENDPOINT"),
		MetricsPort:   getEnv("METRICS_PORT", ":9001"),
	}, nil
}

// parseSameSite maps the REFRESH_COOKIE_SAMESITE env to an http.SameSite mode,
// defaulting to Lax (the safe same-domain choice). "none" is for cross-site
// deployments only and must be paired with Secure cookies.
func parseSameSite(v string) http.SameSite {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "none":
		return http.SameSiteNoneMode
	case "strict":
		return http.SameSiteStrictMode
	default:
		return http.SameSiteLaxMode
	}
}

// parseBool reports whether v is a truthy value; an empty or invalid value is false.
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

// corsOrigins parses the CORS allow-list, defaulting to the local dev web
// origins when unset so cookie-based auth works out of the box in development.
func corsOrigins(v string) []string {
	if origins := splitCSV(v); len(origins) > 0 {
		return origins
	}
	return []string{"http://localhost:3008", "http://localhost:3000"}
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
