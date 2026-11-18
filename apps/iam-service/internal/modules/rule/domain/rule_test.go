package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestValidateRuleName(t *testing.T) {
	t.Parallel()

	t.Run("accept a lowercase key-like slug", func(t *testing.T) {
		assert.NoError(t, ValidateRuleName("alpha_high_amount"))
	})

	t.Run("accept an uppercase / mixed-case slug", func(t *testing.T) {
		assert.NoError(t, ValidateRuleName("AlphaHighAmount"))
	})

	t.Run("accept a slug with digits", func(t *testing.T) {
		assert.NoError(t, ValidateRuleName("rule_v2"))
	})

	t.Run("return validation error when name is empty", func(t *testing.T) {
		err := ValidateRuleName("")
		assert.True(t, errs.IsValidationError(err))
		assert.True(t, errs.IsKey(err, "RULE_NAME_REQUIRED"))
	})

	t.Run("return validation error when name has spaces", func(t *testing.T) {
		err := ValidateRuleName("alpha high amount")
		assert.True(t, errs.IsValidationError(err))
		assert.True(t, errs.IsKey(err, "RULE_NAME_INVALID"))
	})

	t.Run("return validation error when name starts with a digit", func(t *testing.T) {
		err := ValidateRuleName("2nd_rule")
		assert.True(t, errs.IsValidationError(err))
		assert.True(t, errs.IsKey(err, "RULE_NAME_INVALID"))
	})

	t.Run("return validation error when name has a hyphen", func(t *testing.T) {
		err := ValidateRuleName("alpha-high")
		assert.True(t, errs.IsValidationError(err))
		assert.True(t, errs.IsKey(err, "RULE_NAME_INVALID"))
	})
}

func TestCreateRuleLabel(t *testing.T) {
	t.Parallel()

	t.Run("return label with actor as creator and updater", func(t *testing.T) {
		l := CreateRuleLabel(CreateRuleLabelInput{Key: "k", Name: "n", Description: "d", ResultStrategy: "FIRST_MATCH", DefaultOutput: []byte(`1`)}, "actor-1")
		assert.NotEmpty(t, l.ID)
		assert.Equal(t, "k", l.Key)
		assert.Equal(t, "n", l.Name)
		assert.Equal(t, "d", l.Description)
		assert.Equal(t, "FIRST_MATCH", l.ResultStrategy)
		assert.Equal(t, []byte(`1`), l.DefaultOutput)
		assert.Equal(t, "actor-1", l.CreatedByID)
		assert.Equal(t, "actor-1", l.UpdatedByID)
	})

	t.Run("return label with first-match strategy when strategy is empty", func(t *testing.T) {
		l := CreateRuleLabel(CreateRuleLabelInput{Key: "k"}, "actor-1")
		assert.Equal(t, string(FirstMatch), l.ResultStrategy)
	})
}

func TestRuleLabel_Update(t *testing.T) {
	t.Parallel()

	t.Run("return label with new fields when strategy is set", func(t *testing.T) {
		l := RuleLabel{ID: "l1", Key: "k", Name: "old", ResultStrategy: "OLD", CreatedByID: "creator"}
		l.Update(UpdateRuleLabelInput{ID: "l1", Name: "new", Description: "d", ResultStrategy: "FIRST_MATCH", DefaultOutput: []byte(`2`)})
		assert.Equal(t, "new", l.Name)
		assert.Equal(t, "d", l.Description)
		assert.Equal(t, "FIRST_MATCH", l.ResultStrategy)
		assert.Equal(t, []byte(`2`), l.DefaultOutput)
		assert.Equal(t, "k", l.Key)
		assert.Equal(t, "creator", l.CreatedByID)
		assert.Empty(t, l.UpdatedByID)
	})

	t.Run("return label with unchanged strategy when strategy is empty", func(t *testing.T) {
		l := RuleLabel{ID: "l1", ResultStrategy: "FIRST_MATCH", DefaultOutput: []byte(`1`)}
		l.Update(UpdateRuleLabelInput{ID: "l1", Name: "n"})
		assert.Equal(t, "FIRST_MATCH", l.ResultStrategy)
		assert.Nil(t, l.DefaultOutput)
	})
}

func TestRuleLabel_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return label marked deleted at now", func(t *testing.T) {
		l := RuleLabel{ID: "l1"}
		l.SoftDelete()
		if assert.NotNil(t, l.DeletedAt) {
			assert.WithinDuration(t, time.Now(), *l.DeletedAt, time.Second)
		}
		assert.Empty(t, l.UpdatedByID)
	})
}

func TestCreateRule(t *testing.T) {
	t.Parallel()

	t.Run("return rule with compiled condition and actor as creator and updater", func(t *testing.T) {
		org := "org-1"
		in := CreateRuleInput{LabelID: "l1", Name: "alpha", OrgID: &org, Priority: 3, ConditionExpr: "raw", OutputExpr: "1", Enabled: true, Description: "d"}
		r := CreateRule(in, CompiledCondition{Expr: "amount > 1", Clauses: []byte(`{}`)}, "actor-1")
		assert.NotEmpty(t, r.ID)
		assert.Equal(t, "l1", r.LabelID)
		assert.Equal(t, "alpha", r.Name)
		assert.Equal(t, &org, r.OrgID)
		assert.Equal(t, int32(3), r.Priority)
		assert.Equal(t, "amount > 1", r.ConditionExpr)
		assert.Equal(t, []byte(`{}`), r.Clauses)
		assert.Equal(t, "1", r.OutputExpr)
		assert.True(t, r.Enabled)
		assert.Equal(t, "d", r.Description)
		assert.Equal(t, "actor-1", r.CreatedByID)
		assert.Equal(t, "actor-1", r.UpdatedByID)
	})
}

func TestRule_Update(t *testing.T) {
	t.Parallel()

	t.Run("return rule with new fields and compiled condition when updated", func(t *testing.T) {
		org := "org-2"
		r := Rule{ID: "r1", LabelID: "l1", Name: "alpha", ConditionExpr: "old", Clauses: []byte(`{}`), CreatedByID: "creator"}
		r.Update(UpdateRuleInput{ID: "r1", OrgID: &org, Priority: 5, ConditionExpr: "ignored", OutputExpr: "2", Enabled: true, Description: "d"}, CompiledCondition{Expr: "true"})
		assert.Equal(t, &org, r.OrgID)
		assert.Equal(t, int32(5), r.Priority)
		assert.Equal(t, "true", r.ConditionExpr)
		assert.Nil(t, r.Clauses)
		assert.Equal(t, "2", r.OutputExpr)
		assert.True(t, r.Enabled)
		assert.Equal(t, "d", r.Description)
		assert.Equal(t, "l1", r.LabelID)
		assert.Equal(t, "alpha", r.Name)
		assert.Equal(t, "creator", r.CreatedByID)
		assert.Empty(t, r.UpdatedByID)
	})
}

func TestRule_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return rule marked deleted at now", func(t *testing.T) {
		r := Rule{ID: "r1"}
		r.SoftDelete()
		if assert.NotNil(t, r.DeletedAt) {
			assert.WithinDuration(t, time.Now(), *r.DeletedAt, time.Second)
		}
		assert.Empty(t, r.UpdatedByID)
	})
}

func TestRuleLabel_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := RuleLabel{Version: 3}
		x.MarkUpdated("actor-1")
		assert.Equal(t, "actor-1", x.UpdatedByID)
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}

func TestRule_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := Rule{Version: 3}
		x.MarkUpdated("actor-1")
		assert.Equal(t, "actor-1", x.UpdatedByID)
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
