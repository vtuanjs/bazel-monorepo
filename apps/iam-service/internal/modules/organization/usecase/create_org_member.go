package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) CreateOrgMember(ctx context.Context, input domain.CreateOrgMemberInput) (*domain.OrgMember, error) {
	member := domain.NewOrgMember(input)
	actorID := cserver.UserIDFromCtx(ctx)
	member.CreatedByID = &actorID
	return c.repo.InsertOrgMember(ctx, &member)
}
