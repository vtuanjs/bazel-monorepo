package configs_test

import (
	"testing"

	configs "github.com/vtuanjsorg/libs/go/pkg-config"
)

type cfg struct {
	Env      string `yaml:"env"`
	LogLevel string `yaml:"log_level"`
	Port     string `yaml:"port"`
	Database struct {
		URL string `yaml:"url"`
	} `yaml:"database"`
}

func TestLoad_FourLayerMerge(t *testing.T) {
	t.Setenv("APP_COMMON", "env: local\nlog_level: info")
	t.Setenv("APP_CONFIGS", "port: 8082")
	t.Setenv("APP_SECRETS", "database:\n  url: postgresql://localhost/db")
	t.Setenv("APP_OVERRIDE", "")

	c, err := configs.Load[cfg]([]string{"APP_COMMON", "APP_CONFIGS"}, []string{"APP_SECRETS"}, "APP_OVERRIDE")
	if err != nil {
		t.Fatal(err)
	}
	if c.Env != "local" {
		t.Errorf("env: got %q, want local", c.Env)
	}
	if c.Port != "8082" {
		t.Errorf("port: got %q, want 8082", c.Port)
	}
	if c.Database.URL != "postgresql://localhost/db" {
		t.Errorf("database.url: got %q", c.Database.URL)
	}
}

// APP_OVERRIDE wins over all previous layers — this is the .env.yaml behaviour.
func TestLoad_OverrideWinsOverEverything(t *testing.T) {
	t.Setenv("APP_COMMON", "env: local\nlog_level: info")
	t.Setenv("APP_CONFIGS", "port: 8082")
	t.Setenv("APP_SECRETS", "database:\n  url: postgresql://localhost/db")
	t.Setenv("APP_OVERRIDE", "log_level: debug\ndatabase:\n  url: postgresql://override/db")

	c, err := configs.Load[cfg]([]string{"APP_COMMON", "APP_CONFIGS"}, []string{"APP_SECRETS"}, "APP_OVERRIDE")
	if err != nil {
		t.Fatal(err)
	}
	if c.LogLevel != "debug" {
		t.Errorf("log_level: got %q, want debug (override should win over common)", c.LogLevel)
	}
	if c.Database.URL != "postgresql://override/db" {
		t.Errorf("database.url: got %q, want override URL", c.Database.URL)
	}
	if c.Port != "8082" {
		t.Errorf("port: got %q, want 8082 (unoverridden layer preserved)", c.Port)
	}
}

func TestLoad_SkipsEmptyEnvVars(t *testing.T) {
	t.Setenv("APP_COMMON", "env: local")
	t.Setenv("APP_CONFIGS", "")
	t.Setenv("APP_SECRETS", "")
	t.Setenv("APP_OVERRIDE", "")

	c, err := configs.Load[cfg]([]string{"APP_COMMON", "APP_CONFIGS"}, []string{"APP_SECRETS"}, "APP_OVERRIDE")
	if err != nil {
		t.Fatal(err)
	}
	if c.Env != "local" {
		t.Errorf("env: got %q, want local", c.Env)
	}
}

func TestLoad_ReturnsZeroValueWhenNothingSet(t *testing.T) {
	t.Setenv("APP_COMMON", "")
	t.Setenv("APP_CONFIGS", "")

	c, err := configs.Load[cfg]([]string{"APP_COMMON", "APP_CONFIGS"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.Env != "" || c.Port != "" {
		t.Errorf("expected zero value, got %+v", c)
	}
}

func TestLoad_PlainVarsNeverDecrypted(t *testing.T) {
	t.Setenv("APP_COMMON", "env: local\nsops:\n  version: fake")

	c, err := configs.Load[cfg]([]string{"APP_COMMON"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.Env != "local" {
		t.Errorf("env: got %q, want local", c.Env)
	}
}

func TestLoad_InvalidYAMLReturnsError(t *testing.T) {
	t.Setenv("APP_COMMON", "key: [unclosed bracket")

	_, err := configs.Load[cfg]([]string{"APP_COMMON"}, nil)
	if err == nil {
		t.Error("expected error for invalid YAML, got nil")
	}
}
