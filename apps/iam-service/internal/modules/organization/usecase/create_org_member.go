package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (c *Command) CreateOrgMember(ctx context.Context, input domain.CreateOrgMemberInput) (*domain.OrgMember, error) {
	return c.repo.CreateOrgMember(ctx, input)
}
