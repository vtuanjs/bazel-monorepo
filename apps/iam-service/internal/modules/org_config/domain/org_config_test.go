package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewOrgConfig(t *testing.T) {
	t.Parallel()

	t.Run("return org config with input fields and key ID", func(t *testing.T) {
		in := SetOrgConfigInput{OrgID: "org-1", Key: "feature-x", Value: "true"}
		cfg := NewOrgConfig(in, "key-42")
		assert.Equal(t, "org-1", cfg.OrgID)
		assert.Equal(t, "key-42", cfg.KeyID)
		assert.Equal(t, "feature-x", cfg.KeyName)
		assert.Equal(t, "true", cfg.Value)
	})
}
