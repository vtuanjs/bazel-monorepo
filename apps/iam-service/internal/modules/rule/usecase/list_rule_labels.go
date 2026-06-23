package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
)

func (q *query) ListRuleLabels(ctx context.Context) ([]domain.RuleLabelOutput, error) {
	rows, err := q.q.ListRuleLabels(ctx, q.getDB(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]domain.RuleLabelOutput, len(rows))
	for i, row := range rows {
		out[i] = listRuleLabelsRowToOutput(row)
	}
	return out, nil
}
