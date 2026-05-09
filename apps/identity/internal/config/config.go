package config

import (
	configs "github.com/vtuanjsorg/libs/go/pkg-config"
)

type Config struct {
	Env         string         `yaml:"env"`
	LogLevel    string         `yaml:"log_level"`
	Port        string         `yaml:"port"`
	AutoMigrate bool           `yaml:"auto_migrate"`
	Database    DatabaseConfig `yaml:"database"`
}

type DatabaseConfig struct {
	URL string `yaml:"url"`
}

func Load() (*Config, error) {
	return configs.Load[Config]([]string{"APP_COMMON", "APP_CONFIGS"}, []string{"APP_SECRETS"}, "APP_OVERRIDE")
}
