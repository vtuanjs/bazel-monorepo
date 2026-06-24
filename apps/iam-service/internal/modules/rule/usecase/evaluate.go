package usecase

import (
	"context"
	"encoding/json"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	ruledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/db"
)

// EvaluateLabel runs the rules under in.LabelKey applicable to the calling
// tenant against in.Facts and returns the first matching rule's output. When no
// rule matches, it returns the label's default output (Matched=false).
func (q *query) EvaluateLabel(ctx context.Context, in domain.EvaluateInput) (*domain.EvaluateResult, error) {
	label, err := q.q.GetRuleLabelByKey(ctx, q.getDB(ctx), ruledb.GetRuleLabelByKeyParams{Key: in.LabelKey})
	if err != nil {
		return nil, err
	}
	if label == nil {
		return nil, errs.NewNotFoundError("RULE_LABEL_NOT_FOUND", "rule label not found", nil)
	}

	var org *string
	if in.OrgID != "" {
		org = &in.OrgID
	}
	rows, err := q.q.ListRulesForEval(ctx, q.getDB(ctx), ruledb.ListRulesForEvalParams{
		Key:   in.LabelKey,
		OrgID: org,
	})
	if err != nil {
		return nil, err
	}

	facts := in.Facts
	if facts == nil {
		facts = map[string]any{}
	}
	sig := factsSignature(facts)
	env, err := q.engine.envFor(sig, facts)
	if err != nil {
		return nil, errs.NewInternalError("RULE_ENGINE_ENV", "failed to build evaluation environment", err)
	}

	for _, r := range rows {
		matched, err := q.engine.matches(r.ConditionExpr, sig, env, facts)
		if err != nil {
			// A rule whose condition can't evaluate against these facts (e.g. it
			// references a fact that wasn't supplied) simply doesn't match; skip
			// it so one broken rule can't shadow the rest of the label.
			continue
		}
		if !matched {
			continue
		}
		out, err := q.engine.output(r.OutputExpr, sig, env, facts)
		if err != nil {
			return nil, errs.NewInternalError("RULE_OUTPUT_EVAL_FAILED", "failed to evaluate rule output", err)
		}
		return &domain.EvaluateResult{Matched: true, RuleID: r.ID, RuleName: val.DerefStr(r.Name, ""), Output: out}, nil
	}

	// No rule matched → label default output.
	var def any
	if raw := derefBytes(label.DefaultOutput); len(raw) > 0 {
		if err := json.Unmarshal(raw, &def); err != nil {
			return nil, errs.NewInternalError("RULE_DEFAULT_OUTPUT_INVALID", "failed to decode default output", err)
		}
	}
	return &domain.EvaluateResult{Matched: false, Output: def}, nil
}
