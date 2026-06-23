package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewOrgConfig(t *testing.T) {
	t.Parallel()

	t.Run("return org config with input fields", func(t *testing.T) {
		in := SetOrgConfigInput{OrgID: "org-1", KeyID: "key-42", Value: "true"}
		cfg := NewOrgConfig(in)
		assert.Equal(t, "org-1", cfg.OrgID)
		assert.Equal(t, "key-42", cfg.KeyID)
		assert.Equal(t, "true", cfg.Value)
	})
}
