//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type OrgConfigRepository interface {
	GetConfigKeyByName(ctx context.Context, name string) (*ConfigKey, error)
	UpsertOrgConfig(ctx context.Context, input SetOrgConfigInput, keyID string) (*OrgConfig, error)
	SoftDeleteOrgConfig(ctx context.Context, orgID, key, deletedByID string) (*OrgConfig, error)
	GetByOrgAndKey(ctx context.Context, orgID, key string) (*OrgConfig, error)
	ListOrgConfigs(ctx context.Context, input ListOrgConfigsInput) (*ListOrgConfigsResult, error)
}
