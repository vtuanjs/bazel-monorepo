package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	ruledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/db"
)

func (q *query) ListRuleLabelFields(ctx context.Context, labelID string) ([]domain.RuleLabelFieldOutput, error) {
	rows, err := q.q.ListRuleLabelFields(ctx, q.getDB(ctx), ruledb.ListRuleLabelFieldsParams{LabelID: labelID})
	if err != nil {
		return nil, err
	}
	out := make([]domain.RuleLabelFieldOutput, len(rows))
	for i, row := range rows {
		out[i] = listRuleLabelFieldsRowToOutput(row)
	}
	return out, nil
}
