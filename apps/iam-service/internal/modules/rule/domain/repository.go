//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

// RuleRepository is the write path for both aggregates in the module: the
// three-method optimistic-lock pattern per aggregate (Get/Insert/RetryUpdate).
type RuleRepository interface {
	GetRuleLabelByID(ctx context.Context, id string) (*RuleLabel, error)
	InsertRuleLabel(ctx context.Context, l *RuleLabel) (*RuleLabel, error)
	RetryUpdateRuleLabel(ctx context.Context, id string, mutateFn func(*RuleLabel) error) (*RuleLabel, error)

	GetRuleByID(ctx context.Context, id string) (*Rule, error)
	InsertRule(ctx context.Context, r *Rule) (*Rule, error)
	RetryUpdateRule(ctx context.Context, id string, mutateFn func(*Rule) error) (*Rule, error)

	GetRuleLabelFieldByID(ctx context.Context, id string) (*RuleLabelField, error)
	InsertRuleLabelField(ctx context.Context, f *RuleLabelField) (*RuleLabelField, error)
	RetryUpdateRuleLabelField(ctx context.Context, id string, mutateFn func(*RuleLabelField) error) (*RuleLabelField, error)
	ListRuleLabelFields(ctx context.Context, labelID string) ([]RuleLabelField, error)
}
