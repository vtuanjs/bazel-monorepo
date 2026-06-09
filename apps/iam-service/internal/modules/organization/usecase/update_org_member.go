package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) UpdateOrgMember(ctx context.Context, input domain.UpdateOrgMemberInput) (*domain.OrgMember, error) {
	if _, err := c.repo.GetOrgMemberByIDForWrite(ctx, input.OrgID, input.MemberID); err != nil {
		return nil, err
	}
	input.UpdatedByID = cserver.UserIDFromCtx(ctx)
	return c.repo.UpdateOrgMember(ctx, input)
}
