package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
)

func (c *command) UpdateRuleLabel(ctx context.Context, in domain.UpdateRuleLabelInput) (*domain.RuleLabelOutput, error) {
	result, err := c.repo.RetryUpdateRuleLabel(ctx, in.ID, func(l *domain.RuleLabel) error {
		l.Name = in.Name
		l.Description = in.Description
		if in.ResultStrategy != "" {
			l.ResultStrategy = in.ResultStrategy
		}
		l.DefaultOutput = in.DefaultOutput
		l.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToRuleLabelOutput(result), nil
}
