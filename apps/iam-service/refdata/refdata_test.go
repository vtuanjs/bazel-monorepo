package refdata

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestEmbeddedCatalogsAreValid is the guard for the per-branch YAML: every
// data/*.yaml must parse and pass validation (non-empty unique ids, rule
// fields referencing a defined label). It runs in the standard test suite, so
// a bad edit fails CI without needing a database.
func TestEmbeddedCatalogsAreValid(t *testing.T) {
	c, err := load()
	if err != nil {
		t.Fatalf("load embedded catalogs: %v", err)
	}
	if err := c.validate(); err != nil {
		t.Fatalf("validate embedded catalogs: %v", err)
	}
}

func TestValidate_RejectsDuplicateID(t *testing.T) {
	c := &catalogs{ConfigKeys: []configKey{{KeyID: "dup"}, {KeyID: "dup"}}}
	if err := c.validate(); err == nil {
		t.Fatal("expected duplicate config key_id to be rejected")
	}
}

func TestValidate_RejectsDuplicateOrgCodeInValues(t *testing.T) {
	c := &catalogs{ConfigKeys: []configKey{{
		KeyID:  "k",
		Values: []orgConfigValue{{OrgCode: "ALPHA", Value: "1"}, {OrgCode: "ALPHA", Value: "2"}},
	}}}
	if err := c.validate(); err == nil {
		t.Fatal("expected duplicate org_code in values to be rejected")
	}
}

func TestValidate_RejectsEmptyID(t *testing.T) {
	c := &catalogs{Roles: []role{{ID: ""}}}
	if err := c.validate(); err == nil {
		t.Fatal("expected empty role id to be rejected")
	}
}

func TestValidate_RejectsDuplicateFieldIDAcrossLabels(t *testing.T) {
	c := &catalogs{
		Labels: []ruleLabel{
			{ID: "a", Fields: []ruleLabelField{{ID: "dup", FieldType: "NUMBER"}}},
			{ID: "b", Fields: []ruleLabelField{{ID: "dup", FieldType: "NUMBER"}}},
		},
	}
	if err := c.validate(); err == nil {
		t.Fatal("expected duplicate field id across labels to be rejected")
	}
}

func TestValidate_RejectsInvalidFieldType(t *testing.T) {
	c := &catalogs{
		Labels: []ruleLabel{{ID: "l", Fields: []ruleLabelField{{ID: "f", FieldType: "ENUM"}}}},
	}
	if err := c.validate(); err == nil {
		t.Fatal("expected invalid field_type to be rejected")
	}
}

func TestValidate_AcceptsNestedLabelFields(t *testing.T) {
	c := &catalogs{
		Labels: []ruleLabel{
			{ID: "loan_risk", Fields: []ruleLabelField{
				{ID: "loan_risk__amount", FieldType: "NUMBER"},
				{ID: "loan_risk__country", FieldType: "STRING"},
			}},
		},
	}
	if err := c.validate(); err != nil {
		t.Fatalf("expected nested label fields to validate: %v", err)
	}
}

func TestValidate_RejectsInvalidRuleCEL(t *testing.T) {
	c := &catalogs{
		Labels: []ruleLabel{{ID: "l", Rules: []ruleInstance{
			{ID: "r", ConditionExpr: "amount >", OutputExpr: "true"}, // malformed CEL
		}}},
	}
	if err := c.validate(); err == nil {
		t.Fatal("expected malformed condition_expr to be rejected")
	}
}

func TestValidate_RejectsEmptyOrgCode(t *testing.T) {
	c := &catalogs{FeatureFlags: []featureFlag{{ID: "f", OrgCodes: []string{""}}}}
	if err := c.validate(); err == nil {
		t.Fatal("expected empty org_code to be rejected")
	}
}

func TestDefaultBool(t *testing.T) {
	tr := true
	if got := defaultBool(nil, true); got != true {
		t.Errorf("nil should fall back to default true, got %v", got)
	}
	if got := defaultBool(&tr, false); got != true {
		t.Errorf("explicit true should win over default false, got %v", got)
	}
}

func TestRuleLabelRows_MarshalsJSONBFields(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{
		{ID: "with_output", DefaultOutput: map[string]any{"decision": "REVIEW"}},
		{ID: "no_output"}, // nil → JSON null → SQL NULL
	}}
	raw, err := json.Marshal(c.ruleLabelRows())
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	got := string(raw)
	if !strings.Contains(got, `"default_output":{"decision":"REVIEW"}`) {
		t.Errorf("expected nested jsonb object, got %s", got)
	}
	if !strings.Contains(got, `"default_output":null`) {
		t.Errorf("expected null default_output for the absent one, got %s", got)
	}
}

func TestRuleLabelRows_DefaultsResultStrategy(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{{ID: "l"}}}
	if got := c.ruleLabelRows()[0].ResultStrategy; got != defaultResultStrategy {
		t.Errorf("expected %q, got %q", defaultResultStrategy, got)
	}
}

func TestValidate_RejectsRuleWithEmptyCondition(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{
		{ID: "l", Rules: []ruleInstance{{ID: "r", OutputExpr: "{}"}}},
	}}
	if err := c.validate(); err == nil {
		t.Fatal("expected empty condition_expr to be rejected")
	}
}

func TestRuleRows_ResolvesOrgDerivesLabelAndDefaults(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{{
		ID: "loan_risk",
		Rules: []ruleInstance{
			{ID: "scoped", OrgCode: "ALPHA", ConditionExpr: "1", OutputExpr: "{}"},  // resolved
			{ID: "global", ConditionExpr: "1", OutputExpr: "{}"},                    // no org → nil
			{ID: "missing", OrgCode: "GHOST", ConditionExpr: "1", OutputExpr: "{}"}, // unresolved → skipped
		},
	}}}
	rows := c.ruleRows(map[string]string{"ALPHA": "org-alpha"})

	if len(rows) != 2 {
		t.Fatalf("expected 2 rows (unresolved org skipped), got %d", len(rows))
	}
	if rows[0].LabelID != "loan_risk" || rows[0].OrgID == nil || *rows[0].OrgID != "org-alpha" {
		t.Errorf("scoped rule wrong: %+v", rows[0])
	}
	if rows[1].OrgID != nil {
		t.Errorf("global rule should have nil org_id, got %v", *rows[1].OrgID)
	}
	if !rows[0].Enabled || !rows[1].Enabled {
		t.Errorf("enabled should default to true")
	}
}

func TestRuleLabelFieldRows_DeriveLabelID(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{
		{ID: "parent", Fields: []ruleLabelField{{ID: "f1"}}},
	}}
	rows := c.ruleLabelFieldRows()
	if len(rows) != 1 || rows[0].LabelID != "parent" {
		t.Errorf("expected field f1 to inherit label_id=parent, got %+v", rows)
	}
}
