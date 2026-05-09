package configs

import (
	"fmt"
	"os"

	"github.com/getsops/sops/v3/decrypt"
	"gopkg.in/yaml.v3"
)

// Load merges four YAML layers into T in order — later layers override earlier ones:
//
//	plain    → unmarshaled directly (APP_COMMON, APP_CONFIGS)
//	secrets  → auto-decrypted if SOPS-encrypted, then unmarshaled (APP_SECRETS)
//	overrides → unmarshaled directly, wins over everything (APP_OVERRIDE)
//
// Empty env vars are silently skipped. Typical calls:
//
//	configs.Load[Config]([]string{"APP_COMMON", "APP_CONFIGS"}, []string{"APP_SECRETS"}, "APP_OVERRIDE")
//	configs.Load[Config]([]string{"APP_COMMON", "APP_CONFIGS"}, nil)  // no secrets, no override
func Load[T any](plain []string, secrets []string, overrides ...string) (*T, error) {
	var result T
	for _, name := range plain {
		if err := unmarshalEnv(name, &result); err != nil {
			return nil, err
		}
	}
	for _, name := range secrets {
		if err := unmarshalSecret(name, &result); err != nil {
			return nil, err
		}
	}
	for _, name := range overrides {
		if err := unmarshalEnv(name, &result); err != nil {
			return nil, err
		}
	}
	return &result, nil
}

func unmarshalEnv(name string, out any) error {
	raw := os.Getenv(name)
	if raw == "" {
		return nil
	}
	if err := yaml.Unmarshal([]byte(raw), out); err != nil {
		return fmt.Errorf("parse env %s: %w", name, err)
	}
	return nil
}

func unmarshalSecret(name string, out any) error {
	raw := os.Getenv(name)
	if raw == "" {
		return nil
	}
	data, err := decryptIfSops(name, []byte(raw))
	if err != nil {
		return err
	}
	if err := yaml.Unmarshal(data, out); err != nil {
		return fmt.Errorf("parse env %s: %w", name, err)
	}
	return nil
}

// decryptIfSops returns plaintext — decrypts only if the YAML contains a top-level "sops" key.
func decryptIfSops(name string, data []byte) ([]byte, error) {
	var probe struct {
		Sops map[string]any `yaml:"sops"`
	}
	if err := yaml.Unmarshal(data, &probe); err != nil || probe.Sops == nil {
		return data, nil
	}
	plain, err := decrypt.Data(data, "yaml")
	if err != nil {
		return nil, fmt.Errorf("decrypt env %s: %w", name, err)
	}
	return plain, nil
}
