package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/vtuanjsorg/monorepo/libs/go/logger"
)

type Config struct {
	Server           ServerConfig
	Database         DatabaseConfig
	IAMServiceURL    string
	IAMServiceSecret string
	Kafka            KafkaConfig
	Log              LogConfig
	S3               S3Config
	SecretWeb        string
	SecretService    string
	OTLPEnabled      bool
	OTLPEndpoint     string
	MetricsPort      string
}

// S3Config holds credentials for the S3-compatible object store used by StorageService.
type S3Config struct {
	Bucket    string
	Region    string
	AccessKey string
	SecretKey string
	// Endpoint is optional; set for S3-compatible stores (MinIO, etc.).
	Endpoint string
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
	// AllowedOrigins is the CORS allow-list. Empty falls back to the local dev web origins.
	AllowedOrigins []string
}

type DatabaseConfig struct {
	URL string
}

func Load() (*Config, error) {
	return &Config{
		Server: ServerConfig{
			Port:           getEnv("PORT", "4001"),
			AllowedOrigins: corsOrigins(os.Getenv("CORS_ALLOWED_ORIGINS")),
		},
		Database: DatabaseConfig{
			URL: os.Getenv("DATABASE_URL"),
		},
		IAMServiceURL:    getEnv("IAM_SERVICE_URL", "http://localhost:4000"),
		IAMServiceSecret: os.Getenv("IAM_SERVICE_SECRET"),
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
		S3: S3Config{
			Bucket:    os.Getenv("S3_BUCKET"),
			Region:    getEnv("S3_REGION", "ap-southeast-1"),
			AccessKey: os.Getenv("AWS_ACCESS_KEY_ID"),
			SecretKey: os.Getenv("AWS_SECRET_ACCESS_KEY"),
			Endpoint:  os.Getenv("S3_ENDPOINT"),
		},
		SecretWeb:     os.Getenv("SECRET_WEB"),
		SecretService: os.Getenv("SECRET_SERVICE"),
		OTLPEnabled:   parseBool(os.Getenv("OTLP_ENABLED")),
		OTLPEndpoint:  os.Getenv("OTLP_ENDPOINT"),
		MetricsPort:   getEnv("METRICS_PORT", ":9002"),
	}, nil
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
