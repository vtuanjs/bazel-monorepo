package domain

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// LogicAnd / LogicOr combine a condition's clauses.
const (
	LogicAnd = "AND"
	LogicOr  = "OR"
)

// RuleClause is one structured condition: a field key, an operator valid for
// that field's type, and a JSON-able value (number, string, bool, or a slice
// for in/not_in).
type RuleClause struct {
	Field string `json:"field"`
	Op    string `json:"op"`
	Value any    `json:"value"`
}

// RuleCondition is the structured form of a rule's condition: a flat list of
// clauses combined by a single logic operator. It is persisted on the rule
// (clauses_json) and compiled to the CEL condition_expr the engine evaluates.
type RuleCondition struct {
	Logic   string       `json:"logic"`
	Clauses []RuleClause `json:"clauses"`
}

// MarshalJSON-friendly: stored as-is. JSON returns the raw bytes for persistence.
func (c *RuleCondition) JSON() ([]byte, error) {
	return json.Marshal(c)
}

// ValidateAndCompile checks every clause against the label's fields and returns
// the equivalent CEL condition expression. fields is keyed by field key. A
// validation failure returns an errs validation error; the compiled CEL is the
// single source the engine evaluates.
func (c *RuleCondition) ValidateAndCompile(fields map[string]RuleLabelField) (string, error) {
	if len(c.Clauses) == 0 {
		return "", errs.NewValidationError("RULE_CLAUSES_REQUIRED", "at least one clause is required", nil)
	}
	logic := strings.ToUpper(strings.TrimSpace(c.Logic))
	if logic == "" {
		logic = LogicAnd
	}
	if logic != LogicAnd && logic != LogicOr {
		return "", errs.NewValidationError("RULE_CLAUSE_LOGIC_INVALID", "clause logic must be AND or OR", nil)
	}

	frags := make([]string, 0, len(c.Clauses))
	for i, cl := range c.Clauses {
		field, ok := fields[cl.Field]
		if !ok {
			return "", errs.NewValidationError("RULE_CLAUSE_FIELD_UNKNOWN", fmt.Sprintf("clause %d references unknown field %q", i, cl.Field), nil)
		}
		frag, err := compileClause(field, Operator(cl.Op), cl.Value, i)
		if err != nil {
			return "", err
		}
		frags = append(frags, "("+frag+")")
	}

	sep := " && "
	if logic == LogicOr {
		sep = " || "
	}
	return strings.Join(frags, sep), nil
}

// compileClause validates one clause against its field and returns a CEL fragment.
func compileClause(field RuleLabelField, op Operator, value any, idx int) (string, error) {
	ft := FieldType(field.FieldType)
	if !operatorAllowed(ft, op) {
		return "", errs.NewValidationError("RULE_CLAUSE_OP_INVALID", fmt.Sprintf("clause %d: operator %q is not valid for field %q (%s)", idx, op, field.Key, field.FieldType), nil)
	}

	switch op {
	case OpIn, OpNotIn:
		lit, err := listLiteral(field, value, idx)
		if err != nil {
			return "", err
		}
		expr := fmt.Sprintf("%s in %s", field.Key, lit)
		if op == OpNotIn {
			expr = "!(" + expr + ")"
		}
		return expr, nil
	case OpContains:
		lit, err := scalarLiteral(field, value, idx)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s.contains(%s)", field.Key, lit), nil
	case OpStartsWith:
		lit, err := scalarLiteral(field, value, idx)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s.startsWith(%s)", field.Key, lit), nil
	case OpEndsWith:
		lit, err := scalarLiteral(field, value, idx)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s.endsWith(%s)", field.Key, lit), nil
	default: // = != > < >= <=
		lit, err := scalarLiteral(field, value, idx)
		if err != nil {
			return "", err
		}
		cmp := string(op)
		if op == OpEq {
			cmp = "=="
		}
		return fmt.Sprintf("%s %s %s", field.Key, cmp, lit), nil
	}
}

// scalarLiteral validates and renders a single CEL literal for the field's type.
func scalarLiteral(field RuleLabelField, value any, idx int) (string, error) {
	ft := FieldType(field.FieldType)
	switch ft {
	case FieldTypeNumber:
		n, ok := toFloat(value)
		if !ok {
			return "", clauseValueErr(idx, field, "a number")
		}
		return strconv.FormatFloat(n, 'g', -1, 64), nil
	case FieldTypeBool:
		b, ok := value.(bool)
		if !ok {
			return "", clauseValueErr(idx, field, "a boolean")
		}
		return strconv.FormatBool(b), nil
	case FieldTypeString, FieldTypeOrg:
		s, ok := value.(string)
		if !ok {
			return "", clauseValueErr(idx, field, "a string")
		}
		return celString(s), nil
	case FieldTypeSelect:
		s, ok := value.(string)
		if !ok {
			return "", clauseValueErr(idx, field, "a string")
		}
		if err := assertSelectValue(field, s, idx); err != nil {
			return "", err
		}
		return celString(s), nil
	default:
		return "", clauseValueErr(idx, field, "a supported type")
	}
}

// listLiteral validates and renders a CEL list literal for in/not_in.
func listLiteral(field RuleLabelField, value any, idx int) (string, error) {
	items, ok := value.([]any)
	if !ok {
		return "", clauseValueErr(idx, field, "an array")
	}
	if len(items) == 0 {
		return "", errs.NewValidationError("RULE_CLAUSE_VALUE_EMPTY", fmt.Sprintf("clause %d: %q list value must not be empty", idx, field.Key), nil)
	}
	parts := make([]string, 0, len(items))
	for _, it := range items {
		lit, err := scalarLiteral(field, it, idx)
		if err != nil {
			return "", err
		}
		parts = append(parts, lit)
	}
	return "[" + strings.Join(parts, ", ") + "]", nil
}

func assertSelectValue(field RuleLabelField, v string, idx int) error {
	set, err := field.selectValues()
	if err != nil {
		return err
	}
	if set == nil {
		return nil // no options declared → accept any string
	}
	if _, ok := set[v]; !ok {
		return errs.NewValidationError("RULE_CLAUSE_VALUE_NOT_ALLOWED", fmt.Sprintf("clause %d: %q is not an allowed option for field %q", idx, v, field.Key), nil)
	}
	return nil
}

func clauseValueErr(idx int, field RuleLabelField, want string) error {
	return errs.NewValidationError("RULE_CLAUSE_VALUE_INVALID", fmt.Sprintf("clause %d: field %q (%s) expects %s", idx, field.Key, field.FieldType, want), nil)
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

// celString renders s as a CEL double-quoted string literal with escaping.
func celString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
