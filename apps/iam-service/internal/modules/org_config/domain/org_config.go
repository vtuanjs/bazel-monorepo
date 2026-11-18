package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func NewOrgConfig(input SetOrgConfigInput) OrgConfig {
	return OrgConfig{
		OrgID: input.OrgID,
		KeyID: input.KeyID,
		Value: input.Value,
	}
}

// SetOrgConfig builds the org's value for a resolved config key on behalf of
// actorID, who is recorded as both creator and last updater.
func SetOrgConfig(orgID string, key ConfigKey, value, actorID string) OrgConfig {
	cfg := NewOrgConfig(SetOrgConfigInput{OrgID: orgID, KeyID: key.ID, Value: value})
	cfg.KeyName = key.Name
	cfg.CreatedByID = val.PtrStr(actorID)
	cfg.UpdatedByID = val.PtrStr(actorID)
	return cfg
}

// SoftDelete marks the config deleted at now.
func (c *OrgConfig) SoftDelete() {
	now := time.Now().UTC()
	c.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the UPDATE query.
func (c *OrgConfig) MarkUpdated(actorID string) {
	now := time.Now().UTC()
	c.UpdatedAt = &now
	c.UpdatedByID = val.PtrStr(actorID)
}

type ConfigKey struct {
	ID          string
	Name        string
	Description *string
}

type OrgConfig struct {
	ID          string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
	DeletedAt   *time.Time
	Version     int32
	CreatedByID *string
	UpdatedByID *string
	OrgID       string
	KeyID       string
	KeyName     string // denormalized from config_keys.name via JOIN
	Value       string
}
