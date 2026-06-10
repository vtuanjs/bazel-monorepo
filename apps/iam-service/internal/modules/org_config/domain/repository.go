//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type OrgConfigRepository interface {
	GetConfigKeyByName(ctx context.Context, name string) (*ConfigKey, error)
	GetOrgConfigByKeyNameForCmd(ctx context.Context, orgID, keyName string) (*OrgConfig, error)
	SaveOrgConfig(ctx context.Context, cfg OrgConfig) (*OrgConfig, error)
}
