//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type RuleCommandPort interface {
	CreateRuleLabel(ctx context.Context, in CreateRuleLabelInput) (*RuleLabelOutput, error)
	UpdateRuleLabel(ctx context.Context, in UpdateRuleLabelInput) (*RuleLabelOutput, error)
	DeleteRuleLabel(ctx context.Context, id string) error
	CreateRule(ctx context.Context, in CreateRuleInput) (*RuleOutput, error)
	UpdateRule(ctx context.Context, in UpdateRuleInput) (*RuleOutput, error)
	DeleteRule(ctx context.Context, id string) error
	CreateRuleLabelField(ctx context.Context, in CreateRuleLabelFieldInput) (*RuleLabelFieldOutput, error)
	UpdateRuleLabelField(ctx context.Context, in UpdateRuleLabelFieldInput) (*RuleLabelFieldOutput, error)
	DeleteRuleLabelField(ctx context.Context, id string) error
}

type RuleQueryPort interface {
	GetRuleLabel(ctx context.Context, id string) (*RuleLabelOutput, error)
	ListRuleLabels(ctx context.Context) ([]RuleLabelOutput, error)
	ListRules(ctx context.Context, labelID string) ([]RuleOutput, error)
	ListRuleLabelFields(ctx context.Context, labelID string) ([]RuleLabelFieldOutput, error)
	EvaluateLabel(ctx context.Context, in EvaluateInput) (*EvaluateResult, error)
}
