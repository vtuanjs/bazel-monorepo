package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	ruledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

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
		Description:    val.DerefStr(row.Description, ""),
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
		Description:    val.DerefStr(row.Description, ""),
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
		Name:          val.DerefStr(row.Name, ""),
		OrgID:         orgID,
		OrgName:       row.OrgName,
		Priority:      row.Priority,
		ConditionExpr: row.ConditionExpr,
		OutputExpr:    row.OutputExpr,
		Enabled:       row.Enabled,
		Description:   val.DerefStr(row.Description, ""),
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
