package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// fieldSet builds the fields map keyed by key, as the usecase passes it.
func fieldSet(fields ...RuleLabelField) map[string]RuleLabelField {
	m := make(map[string]RuleLabelField, len(fields))
	for _, f := range fields {
		m[f.Key] = f
	}
	return m
}

func numberField(key string) RuleLabelField {
	return RuleLabelField{Key: key, FieldType: string(FieldTypeNumber)}
}

func stringField(key string) RuleLabelField {
	return RuleLabelField{Key: key, FieldType: string(FieldTypeString)}
}

func selectField(key string, optionsJSON string) RuleLabelField {
	return RuleLabelField{Key: key, FieldType: string(FieldTypeSelect), Options: []byte(optionsJSON)}
}

func TestRuleConditionValidateAndCompile(t *testing.T) {
	t.Parallel()

	t.Run("return CEL comparison when number clause is valid", func(t *testing.T) {
		// arrange
		fields := fieldSet(numberField("price"))
		cond := RuleCondition{Clauses: []RuleClause{{Field: "price", Op: ">=", Value: float64(100)}}}
		// act
		expr, err := cond.ValidateAndCompile(fields)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "(price >= 100)", expr)
	})

	t.Run("return == when equality operator is used", func(t *testing.T) {
		fields := fieldSet(numberField("qty"))
		cond := RuleCondition{Clauses: []RuleClause{{Field: "qty", Op: "=", Value: float64(3)}}}
		expr, err := cond.ValidateAndCompile(fields)
		assert.NoError(t, err)
		assert.Equal(t, "(qty == 3)", expr)
	})

	t.Run("return contains call for string contains", func(t *testing.T) {
		fields := fieldSet(stringField("name"))
		cond := RuleCondition{Clauses: []RuleClause{{Field: "name", Op: "contains", Value: "abc"}}}
		expr, err := cond.ValidateAndCompile(fields)
		assert.NoError(t, err)
		assert.Equal(t, `(name.contains("abc"))`, expr)
	})

	t.Run("escape string literals to prevent CEL injection", func(t *testing.T) {
		fields := fieldSet(stringField("name"))
		cond := RuleCondition{Clauses: []RuleClause{{Field: "name", Op: "=", Value: `a"b\c`}}}
		expr, err := cond.ValidateAndCompile(fields)
		assert.NoError(t, err)
		assert.Equal(t, `(name == "a\"b\\c")`, expr)
	})

	t.Run("return list membership for in operator", func(t *testing.T) {
		fields := fieldSet(stringField("country"))
		cond := RuleCondition{Clauses: []RuleClause{{Field: "country", Op: "in", Value: []any{"US", "CA"}}}}
		expr, err := cond.ValidateAndCompile(fields)
		assert.NoError(t, err)
		assert.Equal(t, `(country in ["US", "CA"])`, expr)
	})

	t.Run("negate list membership for not_in operator", func(t *testing.T) {
		fields := fieldSet(selectField("tier", `[{"value":"gold","label":"Gold"}]`))
		cond := RuleCondition{Clauses: []RuleClause{{Field: "tier", Op: "not_in", Value: []any{"gold"}}}}
		expr, err := cond.ValidateAndCompile(fields)
		assert.NoError(t, err)
		assert.Equal(t, `(!(tier in ["gold"]))`, expr)
	})

	t.Run("join multiple clauses with AND by default", func(t *testing.T) {
		fields := fieldSet(numberField("price"), stringField("country"))
		cond := RuleCondition{Clauses: []RuleClause{
			{Field: "price", Op: ">", Value: float64(10)},
			{Field: "country", Op: "=", Value: "US"},
		}}
		expr, err := cond.ValidateAndCompile(fields)
		assert.NoError(t, err)
		assert.Equal(t, `(price > 10) && (country == "US")`, expr)
	})

	t.Run("join clauses with OR when logic is OR", func(t *testing.T) {
		fields := fieldSet(numberField("a"), numberField("b"))
		cond := RuleCondition{Logic: "OR", Clauses: []RuleClause{
			{Field: "a", Op: "=", Value: float64(1)},
			{Field: "b", Op: "=", Value: float64(2)},
		}}
		expr, err := cond.ValidateAndCompile(fields)
		assert.NoError(t, err)
		assert.Equal(t, `(a == 1) || (b == 2)`, expr)
	})

	t.Run("return bool literal for boolean field", func(t *testing.T) {
		fields := fieldSet(RuleLabelField{Key: "active", FieldType: string(FieldTypeBool)})
		cond := RuleCondition{Clauses: []RuleClause{{Field: "active", Op: "=", Value: true}}}
		expr, err := cond.ValidateAndCompile(fields)
		assert.NoError(t, err)
		assert.Equal(t, "(active == true)", expr)
	})

	t.Run("return validation error when clauses are empty", func(t *testing.T) {
		_, err := (&RuleCondition{}).ValidateAndCompile(fieldSet(numberField("price")))
		assert.True(t, errs.IsKey(err, "RULE_CLAUSES_REQUIRED"))
	})

	t.Run("return validation error when logic is unknown", func(t *testing.T) {
		fields := fieldSet(numberField("price"))
		cond := RuleCondition{Logic: "XOR", Clauses: []RuleClause{{Field: "price", Op: "=", Value: float64(1)}}}
		_, err := cond.ValidateAndCompile(fields)
		assert.True(t, errs.IsKey(err, "RULE_CLAUSE_LOGIC_INVALID"))
	})

	t.Run("return validation error when field is unknown", func(t *testing.T) {
		cond := RuleCondition{Clauses: []RuleClause{{Field: "ghost", Op: "=", Value: float64(1)}}}
		_, err := cond.ValidateAndCompile(fieldSet(numberField("price")))
		assert.True(t, errs.IsKey(err, "RULE_CLAUSE_FIELD_UNKNOWN"))
	})

	t.Run("return validation error when operator is not allowed for type", func(t *testing.T) {
		fields := fieldSet(numberField("price"))
		cond := RuleCondition{Clauses: []RuleClause{{Field: "price", Op: "contains", Value: float64(1)}}}
		_, err := cond.ValidateAndCompile(fields)
		assert.True(t, errs.IsKey(err, "RULE_CLAUSE_OP_INVALID"))
	})

	t.Run("return validation error when number clause value is not numeric", func(t *testing.T) {
		fields := fieldSet(numberField("price"))
		cond := RuleCondition{Clauses: []RuleClause{{Field: "price", Op: "=", Value: "not-a-number"}}}
		_, err := cond.ValidateAndCompile(fields)
		assert.True(t, errs.IsKey(err, "RULE_CLAUSE_VALUE_INVALID"))
	})

	t.Run("return validation error when select value is not an allowed option", func(t *testing.T) {
		fields := fieldSet(selectField("tier", `[{"value":"gold","label":"Gold"}]`))
		cond := RuleCondition{Clauses: []RuleClause{{Field: "tier", Op: "=", Value: "platinum"}}}
		_, err := cond.ValidateAndCompile(fields)
		assert.True(t, errs.IsKey(err, "RULE_CLAUSE_VALUE_NOT_ALLOWED"))
	})

	t.Run("return validation error when in value is not a list", func(t *testing.T) {
		fields := fieldSet(stringField("country"))
		cond := RuleCondition{Clauses: []RuleClause{{Field: "country", Op: "in", Value: "US"}}}
		_, err := cond.ValidateAndCompile(fields)
		assert.True(t, errs.IsKey(err, "RULE_CLAUSE_VALUE_INVALID"))
	})

	t.Run("return validation error when in list is empty", func(t *testing.T) {
		fields := fieldSet(stringField("country"))
		cond := RuleCondition{Clauses: []RuleClause{{Field: "country", Op: "in", Value: []any{}}}}
		_, err := cond.ValidateAndCompile(fields)
		assert.True(t, errs.IsKey(err, "RULE_CLAUSE_VALUE_EMPTY"))
	})
}
