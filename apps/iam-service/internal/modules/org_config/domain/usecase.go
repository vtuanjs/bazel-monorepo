//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type OrgConfigCommandPort interface {
	SetOrgConfig(ctx context.Context, input SetOrgConfigInput) (*OrgConfig, error)
	DeleteOrgConfig(ctx context.Context, orgID, key string) (*OrgConfig, error)
}

type OrgConfigQueryPort interface {
	GetOrgConfig(ctx context.Context, orgID, key string) (*OrgConfig, error)
	ListOrgConfigs(ctx context.Context, input ListOrgConfigsInput) (*ListOrgConfigsResult, error)
	ListAllOrgConfigs(ctx context.Context, input ListAllOrgConfigsInput) (*ListAllOrgConfigsResult, error)
	ListConfigs(ctx context.Context, input ListConfigsInput) (*ListConfigsResult, error)
	GetConfig(ctx context.Context, key string) (*ConfigKeySummary, error)
}
