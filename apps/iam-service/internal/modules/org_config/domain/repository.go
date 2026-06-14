//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type OrgConfigRepository interface {
	GetConfigKeyByName(ctx context.Context, name string) (*ConfigKey, error)
	GetOrgConfigByKeyName(ctx context.Context, orgID, keyName string) (*OrgConfig, error)
	GetOrgConfigByID(ctx context.Context, id string) (*OrgConfig, error)
	SaveOrgConfig(ctx context.Context, cfg OrgConfig) (*OrgConfig, error)
	RetryUpdateOrgConfig(ctx context.Context, id string, mutateFn func(*OrgConfig) error) (*OrgConfig, error)
}
