package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	ruledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (q *Query) GetRuleLabel(ctx context.Context, id string) (*domain.RuleLabelOutput, error) {
	row, err := q.q.GetRuleLabelByID(ctx, q.getDB(ctx), ruledb.GetRuleLabelByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("RULE_LABEL_NOT_FOUND", "rule label not found", nil)
	}
	return ruleLabelByIDRowToOutput(*row), nil
}

func (q *Query) ListRuleLabels(ctx context.Context) ([]domain.RuleLabelOutput, error) {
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

func (q *Query) ListRules(ctx context.Context, labelID string) ([]domain.RuleOutput, error) {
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

func (q *Query) ListRuleLabelFields(ctx context.Context, labelID string) ([]domain.RuleLabelFieldOutput, error) {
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

func derefBytes(b *[]byte) []byte {
	if b == nil {
		return nil
	}
	return *b
}

func ruleLabelByIDRowToOutput(row ruledb.GetRuleLabelByIDRow) *domain.RuleLabelOutput {
	var ua = row.CreatedAt
	if row.UpdatedAt != nil {
		ua = *row.UpdatedAt
	}
	return &domain.RuleLabelOutput{
		ID:             row.ID,
		Key:            row.Key,
		Name:           row.Name,
		Description:    val.DerefStr(row.Description),
		ResultStrategy: row.ResultStrategy,
		DefaultOutput:  derefBytes(row.DefaultOutput),
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      ua,
	}
}

func listRuleLabelsRowToOutput(row ruledb.ListRuleLabelsRow) domain.RuleLabelOutput {
	var ua = row.CreatedAt
	if row.UpdatedAt != nil {
		ua = *row.UpdatedAt
	}
	return domain.RuleLabelOutput{
		ID:             row.ID,
		Key:            row.Key,
		Name:           row.Name,
		Description:    val.DerefStr(row.Description),
		ResultStrategy: row.ResultStrategy,
		DefaultOutput:  derefBytes(row.DefaultOutput),
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      ua,
	}
}

func listRulesByLabelRowToOutput(row ruledb.ListRulesByLabelRow) domain.RuleOutput {
	var ua = row.CreatedAt
	if row.UpdatedAt != nil {
		ua = *row.UpdatedAt
	}
	orgID := ""
	if row.OrgID != nil {
		orgID = *row.OrgID
	}
	return domain.RuleOutput{
		ID:            row.ID,
		LabelID:       row.LabelID,
		Name:          val.DerefStr(row.Name),
		OrgID:         orgID,
		OrgName:       row.OrgName,
		Priority:      row.Priority,
		ConditionExpr: row.ConditionExpr,
		OutputExpr:    row.OutputExpr,
		Enabled:       row.Enabled,
		Description:   val.DerefStr(row.Description),
		Clauses:       derefBytes(row.ClausesJson),
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     ua,
	}
}

func listRuleLabelFieldsRowToOutput(row ruledb.ListRuleLabelFieldsRow) domain.RuleLabelFieldOutput {
	var ua = row.CreatedAt
	if row.UpdatedAt != nil {
		ua = *row.UpdatedAt
	}
	return domain.RuleLabelFieldOutput{
		ID:        row.ID,
		LabelID:   row.LabelID,
		Key:       row.Key,
		FieldType: row.FieldType,
		Options:   derefBytes(row.Options),
		SortOrder: row.SortOrder,
		CreatedAt: row.CreatedAt,
		UpdatedAt: ua,
	}
}
