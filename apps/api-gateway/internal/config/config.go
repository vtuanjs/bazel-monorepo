package config

import (
	configs "github.com/vtuanjsorg/libs/go/pkg-config"
)

type Config struct {
	Env         string         `yaml:"env"`
	LogLevel    string         `yaml:"log_level"`
	Port        string         `yaml:"port"`
	IdentityURL string         `yaml:"identity_url"`
	PaymentsURL string         `yaml:"payments_url"`
	Database    DatabaseConfig `yaml:"database"`
}

type DatabaseConfig struct {
	URL string `yaml:"url"`
}

func Load() (*Config, error) {
	return configs.Load[Config]([]string{"APP_COMMON", "APP_CONFIGS"}, nil, "APP_OVERRIDE")
}
