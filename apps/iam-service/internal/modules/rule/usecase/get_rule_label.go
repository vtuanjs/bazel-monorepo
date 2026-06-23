package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	ruledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/db"
)

func (q *query) GetRuleLabel(ctx context.Context, id string) (*domain.RuleLabelOutput, error) {
	row, err := q.q.GetRuleLabelByID(ctx, q.getDB(ctx), ruledb.GetRuleLabelByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("RULE_LABEL_NOT_FOUND", "rule label not found", nil)
	}
	return ruleLabelByIDRowToOutput(*row), nil
}
