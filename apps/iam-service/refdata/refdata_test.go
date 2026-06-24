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

func TestValidate_RejectsDuplicateFieldKeyWithinLabel(t *testing.T) {
	c := &catalogs{
		Labels: []ruleLabel{
			{Key: "a", Fields: []ruleLabelField{
				{Key: "dup", FieldType: "NUMBER"},
				{Key: "dup", FieldType: "NUMBER"},
			}},
		},
	}
	if err := c.validate(); err == nil {
		t.Fatal("expected duplicate field key within a label to be rejected")
	}
}

func TestValidate_AcceptsDuplicateFieldKeyAcrossLabels(t *testing.T) {
	// Field keys are unique only per label ((label_id, key)), so the same key
	// may appear under different labels.
	c := &catalogs{
		Labels: []ruleLabel{
			{Key: "a", Fields: []ruleLabelField{{Key: "amount", FieldType: "NUMBER"}}},
			{Key: "b", Fields: []ruleLabelField{{Key: "amount", FieldType: "NUMBER"}}},
		},
	}
	if err := c.validate(); err != nil {
		t.Fatalf("expected same field key across labels to validate: %v", err)
	}
}

func TestValidate_RejectsDuplicateLabelKey(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{{Key: "dup"}, {Key: "dup"}}}
	if err := c.validate(); err == nil {
		t.Fatal("expected duplicate label key to be rejected")
	}
}

func TestValidate_RejectsInvalidFieldType(t *testing.T) {
	c := &catalogs{
		Labels: []ruleLabel{{Key: "l", Fields: []ruleLabelField{{Key: "f", FieldType: "ENUM"}}}},
	}
	if err := c.validate(); err == nil {
		t.Fatal("expected invalid field_type to be rejected")
	}
}

func TestValidate_AcceptsNestedLabelFields(t *testing.T) {
	c := &catalogs{
		Labels: []ruleLabel{
			{Key: "loan_risk", Fields: []ruleLabelField{
				{Key: "amount", FieldType: "NUMBER"},
				{Key: "country", FieldType: "STRING"},
			}},
		},
	}
	if err := c.validate(); err != nil {
		t.Fatalf("expected nested label fields to validate: %v", err)
	}
}

func TestValidate_RejectsInvalidRuleCEL(t *testing.T) {
	c := &catalogs{
		Labels: []ruleLabel{{Key: "l", Rules: []ruleInstance{
			{Name: "r", ConditionExpr: "amount >", OutputExpr: "true"}, // malformed CEL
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
		{Key: "with_output", DefaultOutput: map[string]any{"decision": "REVIEW"}},
		{Key: "no_output"}, // nil → JSON null → SQL NULL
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
	c := &catalogs{Labels: []ruleLabel{{Key: "l"}}}
	if got := c.ruleLabelRows()[0].ResultStrategy; got != defaultResultStrategy {
		t.Errorf("expected %q, got %q", defaultResultStrategy, got)
	}
}

func TestRuleLabelRows_GeneratesID(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{{Key: "loan_risk"}}}
	if got := c.ruleLabelRows()[0].ID; got == "" {
		t.Error("expected a generated label id")
	}
}

func TestValidate_RejectsRuleWithEmptyCondition(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{
		{Key: "l", Rules: []ruleInstance{{Name: "r", OutputExpr: "{}"}}},
	}}
	if err := c.validate(); err == nil {
		t.Fatal("expected empty condition_expr to be rejected")
	}
}

func TestRuleRows_ResolvesOrgDerivesLabelAndDefaults(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{{
		Key: "loan_risk",
		Rules: []ruleInstance{
			{Name: "scoped", OrgCode: "ALPHA", ConditionExpr: "1", OutputExpr: "{}"},  // resolved
			{Name: "global", ConditionExpr: "1", OutputExpr: "{}"},                    // no org → nil
			{Name: "missing", OrgCode: "GHOST", ConditionExpr: "1", OutputExpr: "{}"}, // unresolved → skipped
		},
	}}}
	rows, err := c.ruleRows(map[string]string{"ALPHA": "org-alpha"})
	if err != nil {
		t.Fatalf("ruleRows: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("expected 2 rows (unresolved org skipped), got %d", len(rows))
	}
	if rows[0].LabelKey != "loan_risk" || rows[0].OrgID == nil || *rows[0].OrgID != "org-alpha" {
		t.Errorf("scoped rule wrong: %+v", rows[0])
	}
	if rows[1].OrgID != nil {
		t.Errorf("global rule should have nil org_id, got %v", *rows[1].OrgID)
	}
	if !rows[0].Enabled || !rows[1].Enabled {
		t.Errorf("enabled should default to true")
	}
}

// numberLabel is a label exposing a single NUMBER field `amount`, used by the
// structured-condition tests.
func numberLabel(rules []ruleInstance) ruleLabel {
	return ruleLabel{
		Key:    "loan_risk",
		Fields: []ruleLabelField{{Key: "amount", FieldType: "NUMBER"}},
		Rules:  rules,
	}
}

func TestValidate_AcceptsStructuredCondition(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{numberLabel([]ruleInstance{{
		Name:       "r",
		Condition:  &ruleCondition{Logic: "AND", Clauses: []ruleClause{{Field: "amount", Op: ">", Value: 1000000}}},
		OutputExpr: "{}",
	}})}}
	if err := c.validate(); err != nil {
		t.Fatalf("expected structured condition to validate: %v", err)
	}
}

func TestValidate_RejectsClauseUnknownField(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{numberLabel([]ruleInstance{{
		Name:       "r",
		Condition:  &ruleCondition{Clauses: []ruleClause{{Field: "ghost", Op: ">", Value: 1}}},
		OutputExpr: "{}",
	}})}}
	if err := c.validate(); err == nil {
		t.Fatal("expected clause referencing unknown field to be rejected")
	}
}

func TestValidate_RejectsBothConditionForms(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{numberLabel([]ruleInstance{{
		Name:          "r",
		ConditionExpr: "amount > 1",
		Condition:     &ruleCondition{Clauses: []ruleClause{{Field: "amount", Op: ">", Value: 1}}},
		OutputExpr:    "{}",
	}})}}
	if err := c.validate(); err == nil {
		t.Fatal("expected setting both condition_expr and condition to be rejected")
	}
}

func TestRuleRows_StructuredConditionCompilesToExprAndClauses(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{numberLabel([]ruleInstance{{
		Name:       "r",
		Condition:  &ruleCondition{Logic: "AND", Clauses: []ruleClause{{Field: "amount", Op: ">", Value: 1000000}}},
		OutputExpr: "{}",
	}})}}
	rows, err := c.ruleRows(map[string]string{})
	if err != nil {
		t.Fatalf("ruleRows: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
	if rows[0].ConditionExpr != "(amount > 1e+06)" {
		t.Errorf("expected compiled CEL expr, got %q", rows[0].ConditionExpr)
	}
	// clauses_json must be the structured form, marshaled as a JSON object (not
	// a base64 []byte) so jsonb_to_recordset stores it as jsonb.
	raw, err := json.Marshal(rows[0])
	if err != nil {
		t.Fatalf("marshal row: %v", err)
	}
	if !strings.Contains(string(raw), `"clauses_json":{"logic":"AND"`) {
		t.Errorf("expected structured clauses_json object, got %s", raw)
	}
}

func TestRuleRows_RawCELHasNullClauses(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{{Key: "l", Rules: []ruleInstance{
		{Name: "r", ConditionExpr: "amount > 1", OutputExpr: "{}"},
	}}}}
	rows, err := c.ruleRows(map[string]string{})
	if err != nil {
		t.Fatalf("ruleRows: %v", err)
	}
	raw, err := json.Marshal(rows[0])
	if err != nil {
		t.Fatalf("marshal row: %v", err)
	}
	if !strings.Contains(string(raw), `"clauses_json":null`) {
		t.Errorf("expected null clauses_json for raw CEL, got %s", raw)
	}
}

func TestRuleLabelFieldRows_DeriveLabelKeyAndGenerateID(t *testing.T) {
	c := &catalogs{Labels: []ruleLabel{
		{Key: "parent", Fields: []ruleLabelField{{Key: "f1", FieldType: "NUMBER"}}},
	}}
	rows := c.ruleLabelFieldRows()
	if len(rows) != 1 || rows[0].LabelKey != "parent" {
		t.Errorf("expected field f1 to reference label_key=parent, got %+v", rows)
	}
	if rows[0].ID == "" {
		t.Error("expected a generated field id")
	}
}
