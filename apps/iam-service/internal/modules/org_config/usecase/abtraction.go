//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
)

type OrgConfigCommandPort interface {
	SetOrgConfig(ctx context.Context, input domain.SetOrgConfigInput) (*domain.OrgConfig, error)
	DeleteOrgConfig(ctx context.Context, orgID, key string, deletedByID string) (*domain.OrgConfig, error)
}

type OrgConfigQueryPort interface {
	GetOrgConfig(ctx context.Context, orgID, key string) (*domain.OrgConfig, error)
	ListOrgConfigs(ctx context.Context, input domain.ListOrgConfigsInput) (*domain.ListOrgConfigsResult, error)
}

type Command struct {
	repo domain.Repository
}

func NewCommand(repo domain.Repository) *Command {
	return &Command{repo: repo}
}

type Query struct {
	repo domain.Repository
}

func NewQuery(repo domain.Repository) *Query {
	return &Query{repo: repo}
}
