//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type Repository interface {
	GetConfigKeyByName(ctx context.Context, name string) (*ConfigKey, error)
	UpsertOrgConfig(ctx context.Context, input SetOrgConfigInput, keyID string) (*OrgConfig, error)
	SoftDeleteOrgConfig(ctx context.Context, orgID, key string, deletedByID string) (*OrgConfig, error)
	GetOrgConfigByKey(ctx context.Context, orgID, key string) (*OrgConfig, error)
	ListOrgConfigs(ctx context.Context, input ListOrgConfigsInput) (*ListOrgConfigsResult, error)
}
