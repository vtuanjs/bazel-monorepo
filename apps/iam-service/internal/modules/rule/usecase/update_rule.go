package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
)

// UpdateRule updates a rule's mutable fields. name is immutable — set once on
// create — so it is intentionally not part of UpdateRuleInput or the mutation.
func (c *command) UpdateRule(ctx context.Context, in domain.UpdateRuleInput) (*domain.RuleOutput, error) {
	result, err := c.repo.RetryUpdateRule(ctx, in.ID, func(r *domain.Rule) error {
		expr, clauses, err := c.resolveCondition(ctx, r.LabelID, in.ConditionExpr, in.Condition)
		if err != nil {
			return err
		}
		if err := c.engine.validate(expr, in.OutputExpr); err != nil {
			return err
		}
		r.OrgID = in.OrgID
		r.Priority = in.Priority
		r.ConditionExpr = expr
		r.Clauses = clauses
		r.OutputExpr = in.OutputExpr
		r.Enabled = in.Enabled
		r.Description = in.Description
		r.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToRuleOutput(result), nil
}
