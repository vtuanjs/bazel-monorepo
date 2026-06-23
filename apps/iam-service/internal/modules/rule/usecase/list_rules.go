package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	ruledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/db"
)

func (q *query) ListRules(ctx context.Context, labelID string) ([]domain.RuleOutput, error) {
	rows, err := q.q.ListRulesByLabel(ctx, q.getDB(ctx), ruledb.ListRulesByLabelParams{LabelID: labelID})
	if err != nil {
		return nil, err
	}
	out := make([]domain.RuleOutput, len(rows))
	for i, row := range rows {
		out[i] = listRulesByLabelRowToOutput(row)
	}
	return out, nil
}
