package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) CreateOrgMember(ctx context.Context, input domain.CreateOrgMemberInput) (*domain.OrgMember, error) {
	input.CreatedByID = cserver.UserIDFromCtx(ctx)
	return c.repo.CreateOrgMember(ctx, input)
}
