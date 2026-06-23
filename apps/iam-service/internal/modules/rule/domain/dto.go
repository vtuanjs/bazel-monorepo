package domain

import "time"

type CreateRuleLabelInput struct {
	Key            string
	Name           string
	Description    string
	ResultStrategy string
	DefaultOutput  []byte
}

type UpdateRuleLabelInput struct {
	ID             string
	Name           string
	Description    string
	ResultStrategy string
	DefaultOutput  []byte
}

type CreateRuleInput struct {
	LabelID       string
	TenantID      *string
	Priority      int32
	ConditionExpr string         // raw CEL; used only when Condition is nil (advanced mode)
	Condition     *RuleCondition // structured clauses; compiled to ConditionExpr when set
	OutputExpr    string
	Enabled       bool
	Description   string
}

type UpdateRuleInput struct {
	ID            string
	TenantID      *string
	Priority      int32
	ConditionExpr string
	Condition     *RuleCondition
	OutputExpr    string
	Enabled       bool
	Description   string
}

type CreateRuleLabelFieldInput struct {
	LabelID   string
	Key       string
	Name      string
	FieldType string
	Options   []byte
	Required  bool
	SortOrder int32
}

type UpdateRuleLabelFieldInput struct {
	ID        string
	Name      string
	FieldType string
	Options   []byte
	Required  bool
	SortOrder int32
}

// EvaluateInput carries the decision-point key, the calling tenant, and the
// facts the rules are evaluated against.
type EvaluateInput struct {
	LabelKey string
	TenantID string
	Facts    map[string]any
}

// EvaluateResult is the outcome of evaluating a label. When Matched is false the
// Output is the label's default (and RuleID is empty).
type EvaluateResult struct {
	Matched bool
	RuleID  string
	Output  any
}

type RuleLabelOutput struct {
	ID             string    `json:"id"`
	Key            string    `json:"key"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	ResultStrategy string    `json:"result_strategy"`
	DefaultOutput  []byte    `json:"default_output"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type RuleOutput struct {
	ID            string    `json:"id"`
	LabelID       string    `json:"label_id"`
	TenantID      string    `json:"tenant_id"`
	Priority      int32     `json:"priority"`
	ConditionExpr string    `json:"condition_expr"`
	OutputExpr    string    `json:"output_expr"`
	Enabled       bool      `json:"enabled"`
	Description   string    `json:"description"`
	Clauses       []byte    `json:"clauses"` // raw JSON RuleCondition; nil when raw CEL
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type RuleLabelFieldOutput struct {
	ID        string    `json:"id"`
	LabelID   string    `json:"label_id"`
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	FieldType string    `json:"field_type"`
	Options   []byte    `json:"options"`
	Required  bool      `json:"required"`
	SortOrder int32     `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ToRuleLabelFieldOutput(f *RuleLabelField) *RuleLabelFieldOutput {
	return &RuleLabelFieldOutput{
		ID:        f.ID,
		LabelID:   f.LabelID,
		Key:       f.Key,
		Name:      f.Name,
		FieldType: f.FieldType,
		Options:   f.Options,
		Required:  f.Required,
		SortOrder: f.SortOrder,
		CreatedAt: f.CreatedAt,
		UpdatedAt: f.UpdatedAt,
	}
}

func ToRuleLabelOutput(l *RuleLabel) *RuleLabelOutput {
	return &RuleLabelOutput{
		ID:             l.ID,
		Key:            l.Key,
		Name:           l.Name,
		Description:    l.Description,
		ResultStrategy: l.ResultStrategy,
		DefaultOutput:  l.DefaultOutput,
		CreatedAt:      l.CreatedAt,
		UpdatedAt:      l.UpdatedAt,
	}
}

func ToRuleOutput(r *Rule) *RuleOutput {
	tenantID := ""
	if r.TenantID != nil {
		tenantID = *r.TenantID
	}
	return &RuleOutput{
		ID:            r.ID,
		LabelID:       r.LabelID,
		TenantID:      tenantID,
		Priority:      r.Priority,
		ConditionExpr: r.ConditionExpr,
		OutputExpr:    r.OutputExpr,
		Enabled:       r.Enabled,
		Description:   r.Description,
		Clauses:       r.Clauses,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
}
