package config

import "os"

type Config struct {
	ServiceName string
	Port        string
	LogLevel    string
	Env         string
	AutoMigrate string
}

func Load() *Config {
	return &Config{
		ServiceName: "api-gateway",
		Port:        getEnv("PORT", "8080"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		Env:         getEnv("ENV", "development"),
		AutoMigrate: getEnv("AUTO_MIGRATE", "false"),
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
