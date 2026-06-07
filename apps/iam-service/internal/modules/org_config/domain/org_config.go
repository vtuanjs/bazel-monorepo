package domain

import "time"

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
	Version     int
	CreatedByID *string
	UpdatedByID *string
	OrgID       string
	KeyID       string
	KeyName     string // denormalized from config_keys.name via JOIN
	Value       string
}

type SetOrgConfigInput struct {
	OrgID       string
	Key         string // config_keys.name slug
	Value       string
	CreatedByID string
}

type ListOrgConfigsInput struct {
	OrgID string
	Skip  int
	Limit int
}

type ListOrgConfigsResult struct {
	Items []OrgConfig
	Total int
}
