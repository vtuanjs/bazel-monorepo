package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
)

func (c *Command) SetOrgConfig(ctx context.Context, input domain.SetOrgConfigInput) (*domain.OrgConfig, error) {
	// resolve key name → key_id; return ErrConfigKeyNotFound if unregistered
	key, err := c.repo.GetConfigKeyByName(ctx, input.Key)
	if err != nil {
		return nil, err // already ErrConfigKeyNotFound from repo
	}
	return c.repo.UpsertOrgConfig(ctx, input, key.ID)
}
