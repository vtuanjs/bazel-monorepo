package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
)

func (c *command) CreateRule(ctx context.Context, in domain.CreateRuleInput) (*domain.RuleOutput, error) {
	if err := domain.ValidateRuleName(in.Name); err != nil {
		return nil, err
	}
	expr, clauses, err := c.resolveCondition(ctx, in.LabelID, in.ConditionExpr, in.Condition)
	if err != nil {
		return nil, err
	}
	if err := c.engine.validate(expr, in.OutputExpr); err != nil {
		return nil, err
	}
	r := domain.NewRule(in)
	r.ConditionExpr = expr
	r.Clauses = clauses
	actorID := cserver.UserIDFromCtx(ctx)
	r.CreatedByID = actorID
	r.UpdatedByID = actorID
	saved, err := c.repo.InsertRule(ctx, &r)
	if err != nil {
		return nil, err
	}
	return domain.ToRuleOutput(saved), nil
}
