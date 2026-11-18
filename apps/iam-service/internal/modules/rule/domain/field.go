package domain

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// FieldType constrains which operators and value shapes a label field accepts.
type FieldType string

const (
	FieldTypeNumber FieldType = "NUMBER" // numeric comparisons
	FieldTypeString FieldType = "STRING" // text comparisons
	FieldTypeBool   FieldType = "BOOL"   // boolean equality
	FieldTypeSelect FieldType = "SELECT" // value constrained to a fixed option set
)

// Operator is a comparison token the builder offers for a clause. Each operator
// is valid only for certain field types (see OperatorsByType).
type Operator string

const (
	OpEq         Operator = "="
	OpNeq        Operator = "!="
	OpGt         Operator = ">"
	OpLt         Operator = "<"
	OpGte        Operator = ">="
	OpLte        Operator = "<="
	OpContains   Operator = "contains"
	OpStartsWith Operator = "starts_with"
	OpEndsWith   Operator = "ends_with"
	OpIn         Operator = "in"
	OpNotIn      Operator = "not_in"
)

// OperatorsByType is the source of truth for which operators each field type
// allows. The UI reads it (ListFieldOperators) and the server enforces it.
var OperatorsByType = map[FieldType][]Operator{
	FieldTypeNumber: {OpEq, OpNeq, OpGt, OpLt, OpGte, OpLte},
	FieldTypeString: {OpEq, OpNeq, OpContains, OpStartsWith, OpEndsWith, OpIn},
	FieldTypeBool:   {OpEq, OpNeq},
	FieldTypeSelect: {OpEq, OpNeq, OpIn, OpNotIn},
}

// IsValidFieldType reports whether t is a known field type.
func IsValidFieldType(t string) bool {
	_, ok := OperatorsByType[FieldType(t)]
	return ok
}

// ValidateFieldOptions validates that options are consistent with the field type.
// SELECT requires a non-empty JSON array of {value} objects with no blank values.
// All other types must supply no options.
func ValidateFieldOptions(fieldType string, options []byte) error {
	if FieldType(fieldType) == FieldTypeSelect {
		if len(options) == 0 {
			return errs.NewValidationError("RULE_FIELD_OPTIONS_REQUIRED", "SELECT field requires at least one option", nil)
		}
		var opts []SelectOption
		if err := json.Unmarshal(options, &opts); err != nil {
			return errs.NewValidationError("RULE_FIELD_OPTIONS_INVALID", "options must be a JSON array of {value}", err)
		}
		if len(opts) == 0 {
			return errs.NewValidationError("RULE_FIELD_OPTIONS_REQUIRED", "SELECT field requires at least one option", nil)
		}
		for i, o := range opts {
			if o.Value == "" {
				return errs.NewValidationError("RULE_FIELD_OPTION_VALUE_REQUIRED", fmt.Sprintf("option[%d]: value is required", i), nil)
			}
		}
		return nil
	}
	if len(options) > 0 {
		return errs.NewValidationError("RULE_FIELD_OPTIONS_NOT_ALLOWED", "options are only valid for SELECT fields", nil)
	}
	return nil
}

// operatorAllowed reports whether op is valid for field type t.
func operatorAllowed(t FieldType, op Operator) bool {
	return slices.Contains(OperatorsByType[t], op)
}

// SelectOption is one allowed choice for a SELECT field, stored in Options.
type SelectOption struct {
	Value string `json:"value"`
}

// RuleLabelField is one typed fact a label exposes to its rule builder.
type RuleLabelField struct {
	ID          string
	LabelID     string
	Key         string
	FieldType   string
	Options     []byte // raw JSON; SELECT: []SelectOption; nil otherwise
	SortOrder   int32
	CreatedByID string
	UpdatedByID string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	Version     int32
}

// selectValues returns the allowed values of a SELECT field; empty for others.
func (f *RuleLabelField) selectValues() (map[string]struct{}, error) {
	if FieldType(f.FieldType) != FieldTypeSelect || len(f.Options) == 0 {
		return nil, nil
	}
	var opts []SelectOption
	if err := json.Unmarshal(f.Options, &opts); err != nil {
		return nil, errs.NewInternalError("RULE_FIELD_OPTIONS_INVALID", "stored field options are not valid JSON", err)
	}
	set := make(map[string]struct{}, len(opts))
	for _, o := range opts {
		set[o.Value] = struct{}{}
	}
	return set, nil
}

// NewRuleLabelField builds a fresh field aggregate. Version is DB-managed.
func NewRuleLabelField(in CreateRuleLabelFieldInput) (RuleLabelField, error) {
	if !IsValidFieldType(in.FieldType) {
		return RuleLabelField{}, errs.NewValidationError("RULE_FIELD_TYPE_INVALID", "unknown field type: "+in.FieldType, nil)
	}
	if in.Key == "" {
		return RuleLabelField{}, errs.NewValidationError("RULE_FIELD_KEY_REQUIRED", "field key is required", nil)
	}
	if err := ValidateFieldOptions(in.FieldType, in.Options); err != nil {
		return RuleLabelField{}, err
	}
	now := time.Now().UTC()
	return RuleLabelField{
		ID:        idutil.Uuidv7(),
		LabelID:   in.LabelID,
		Key:       in.Key,
		FieldType: in.FieldType,
		Options:   in.Options,
		SortOrder: in.SortOrder,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// ValidateFieldDefinition checks a field's type is known and its options are
// consistent with that type.
func ValidateFieldDefinition(fieldType string, options []byte) error {
	if !IsValidFieldType(fieldType) {
		return errs.NewValidationError("RULE_FIELD_TYPE_INVALID", "unknown field type: "+fieldType, nil)
	}
	return ValidateFieldOptions(fieldType, options)
}

// CreateRuleLabelField validates and builds a new field on behalf of actorID,
// who is recorded as both creator and last updater.
func CreateRuleLabelField(in CreateRuleLabelFieldInput, actorID string) (RuleLabelField, error) {
	f, err := NewRuleLabelField(in)
	if err != nil {
		return RuleLabelField{}, err
	}
	f.CreatedByID = actorID
	f.UpdatedByID = actorID
	return f, nil
}

// Update applies the mutable fields of in; LabelID and Key are immutable.
// The definition must already be validated (ValidateFieldDefinition).
func (f *RuleLabelField) Update(in UpdateRuleLabelFieldInput) {
	f.FieldType = in.FieldType
	f.Options = in.Options
	f.SortOrder = in.SortOrder
}

func (f *RuleLabelField) SoftDelete() {
	now := time.Now().UTC()
	f.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the UPDATE query.
func (f *RuleLabelField) MarkUpdated(actorID string) {
	f.UpdatedAt = time.Now().UTC()
	f.UpdatedByID = actorID
}
