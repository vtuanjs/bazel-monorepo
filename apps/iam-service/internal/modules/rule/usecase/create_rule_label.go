package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
)

func (c *command) CreateRuleLabel(ctx context.Context, in domain.CreateRuleLabelInput) (*domain.RuleLabelOutput, error) {
	l := domain.NewRuleLabel(in)
	actorID := cserver.UserIDFromCtx(ctx)
	l.CreatedByID = actorID
	l.UpdatedByID = actorID
	saved, err := c.repo.InsertRuleLabel(ctx, &l)
	if err != nil {
		return nil, err
	}
	return domain.ToRuleLabelOutput(saved), nil
}
