package domain

import (
	"testing"
	"time"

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

func TestSetOrgConfig(t *testing.T) {
	t.Parallel()

	t.Run("return org config for resolved key with actor as creator and updater", func(t *testing.T) {
		cfg := SetOrgConfig("org-1", ConfigKey{ID: "key-uuid", Name: "max_users"}, "10", "actor-1")
		assert.Equal(t, "org-1", cfg.OrgID)
		assert.Equal(t, "key-uuid", cfg.KeyID)
		assert.Equal(t, "max_users", cfg.KeyName)
		assert.Equal(t, "10", cfg.Value)
		if assert.NotNil(t, cfg.CreatedByID) {
			assert.Equal(t, "actor-1", *cfg.CreatedByID)
		}
		if assert.NotNil(t, cfg.UpdatedByID) {
			assert.Equal(t, "actor-1", *cfg.UpdatedByID)
		}
	})

	t.Run("return org config with nil actor fields when actor is empty", func(t *testing.T) {
		cfg := SetOrgConfig("org-1", ConfigKey{ID: "key-uuid", Name: "max_users"}, "10", "")
		assert.Nil(t, cfg.CreatedByID)
		assert.Nil(t, cfg.UpdatedByID)
	})
}

func TestOrgConfig_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return org config marked deleted at now", func(t *testing.T) {
		cfg := OrgConfig{ID: "cfg-1", KeyName: "max_users"}
		cfg.SoftDelete()
		if assert.NotNil(t, cfg.DeletedAt) {
			assert.WithinDuration(t, time.Now(), *cfg.DeletedAt, time.Second)
		}
		assert.Nil(t, cfg.UpdatedByID)
		assert.Equal(t, "max_users", cfg.KeyName)
	})
}

func TestOrgConfig_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := OrgConfig{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		if assert.NotNil(t, x.UpdatedAt) {
			assert.WithinDuration(t, time.Now(), *x.UpdatedAt, time.Second)
			assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		}
		assert.EqualValues(t, 3, x.Version)
	})
}
