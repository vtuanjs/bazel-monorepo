package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) CreateRuleLabel(ctx context.Context, in domain.CreateRuleLabelInput) (*domain.RuleLabelOutput, error) {
	l := domain.CreateRuleLabel(in, cserver.UserIDFromCtx(ctx))
	saved, err := c.repo.InsertRuleLabel(ctx, &l)
	if err != nil {
		return nil, err
	}
	return domain.ToRuleLabelOutput(saved), nil
}

func (c *Command) UpdateRuleLabel(ctx context.Context, in domain.UpdateRuleLabelInput) (*domain.RuleLabelOutput, error) {
	result, err := c.repo.RetryUpdateRuleLabel(ctx, in.ID, func(l *domain.RuleLabel) error {
		l.Update(in)
		l.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToRuleLabelOutput(result), nil
}

func (c *Command) DeleteRuleLabel(ctx context.Context, id string) error {
	_, err := c.repo.RetryUpdateRuleLabel(ctx, id, func(l *domain.RuleLabel) error {
		l.SoftDelete()
		l.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}

func (c *Command) CreateRuleLabelField(ctx context.Context, in domain.CreateRuleLabelFieldInput) (*domain.RuleLabelFieldOutput, error) {
	f, err := domain.CreateRuleLabelField(in, cserver.UserIDFromCtx(ctx))
	if err != nil {
		return nil, err
	}
	saved, err := c.repo.InsertRuleLabelField(ctx, &f)
	if err != nil {
		return nil, err
	}
	return domain.ToRuleLabelFieldOutput(saved), nil
}

func (c *Command) UpdateRuleLabelField(ctx context.Context, in domain.UpdateRuleLabelFieldInput) (*domain.RuleLabelFieldOutput, error) {
	if err := domain.ValidateFieldDefinition(in.FieldType, in.Options); err != nil {
		return nil, err
	}
	result, err := c.repo.RetryUpdateRuleLabelField(ctx, in.ID, func(f *domain.RuleLabelField) error {
		f.Update(in)
		f.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToRuleLabelFieldOutput(result), nil
}

func (c *Command) DeleteRuleLabelField(ctx context.Context, id string) error {
	_, err := c.repo.RetryUpdateRuleLabelField(ctx, id, func(f *domain.RuleLabelField) error {
		f.SoftDelete()
		f.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}

func (c *Command) CreateRule(ctx context.Context, in domain.CreateRuleInput) (*domain.RuleOutput, error) {
	if err := domain.ValidateRuleName(in.Name); err != nil {
		return nil, err
	}
	expr, clauses, err := c.resolveCondition(ctx, in.LabelID, in.ConditionExpr, in.Condition)
	if err != nil {
		return nil, err
	}
	if err := c.engine.validate(expr, in.OutputExpr); err != nil {
		return nil, err
	}
	r := domain.CreateRule(in, domain.CompiledCondition{Expr: expr, Clauses: clauses}, cserver.UserIDFromCtx(ctx))
	saved, err := c.repo.InsertRule(ctx, &r)
	if err != nil {
		return nil, err
	}
	return domain.ToRuleOutput(saved), nil
}

// UpdateRule updates a rule's mutable fields. name is immutable — set once on
// create — so it is intentionally not part of UpdateRuleInput or the mutation.
func (c *Command) UpdateRule(ctx context.Context, in domain.UpdateRuleInput) (*domain.RuleOutput, error) {
	result, err := c.repo.RetryUpdateRule(ctx, in.ID, func(r *domain.Rule) error {
		expr, clauses, err := c.resolveCondition(ctx, r.LabelID, in.ConditionExpr, in.Condition)
		if err != nil {
			return err
		}
		if err := c.engine.validate(expr, in.OutputExpr); err != nil {
			return err
		}
		r.Update(in, domain.CompiledCondition{Expr: expr, Clauses: clauses})
		r.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToRuleOutput(result), nil
}

func (c *Command) DeleteRule(ctx context.Context, id string) error {
	_, err := c.repo.RetryUpdateRule(ctx, id, func(r *domain.Rule) error {
		r.SoftDelete()
		r.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}
