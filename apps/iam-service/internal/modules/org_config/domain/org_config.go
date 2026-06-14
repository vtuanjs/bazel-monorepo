package domain

import "time"

func NewOrgConfig(input SetOrgConfigInput, keyID string) OrgConfig {
	return OrgConfig{
		OrgID:   input.OrgID,
		KeyID:   keyID,
		KeyName: input.Key,
		Value:   input.Value,
	}
}

type ConfigKey struct {
	ID          string
	Name        string
	Description *string
	ValueType   string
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
