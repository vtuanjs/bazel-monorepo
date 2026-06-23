package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
)

func (c *command) CreateRuleLabelField(ctx context.Context, in domain.CreateRuleLabelFieldInput) (*domain.RuleLabelFieldOutput, error) {
	f, err := domain.NewRuleLabelField(in)
	if err != nil {
		return nil, err
	}
	actorID := cserver.UserIDFromCtx(ctx)
	f.CreatedByID = actorID
	f.UpdatedByID = actorID
	saved, err := c.repo.InsertRuleLabelField(ctx, &f)
	if err != nil {
		return nil, err
	}
	return domain.ToRuleLabelFieldOutput(saved), nil
}
