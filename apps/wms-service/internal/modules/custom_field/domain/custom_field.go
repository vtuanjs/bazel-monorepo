package domain

import (
	"encoding/json"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// FieldType is a custom_field_type enum value. The set is the union of the
// legacy WMS and TMS `ECustomFieldType` enums, values kept verbatim.
// SIGNATURE came from WMS only; DATE_RANGE_PICKER and ADDRESS from TMS only.
type FieldType string

const (
	FieldTypeText            FieldType = "TEXT"
	FieldTypeNumber          FieldType = "NUMBER"
	FieldTypeSelect          FieldType = "SELECT"
	FieldTypeDate            FieldType = "DATE"
	FieldTypeTime            FieldType = "TIME"
	FieldTypeDateTime        FieldType = "DATE_TIME"
	FieldTypeDateRangePicker FieldType = "DATE_RANGE_PICKER"
	FieldTypeRangePicker     FieldType = "RANGE_PICKER"
	FieldTypeCheckbox        FieldType = "CHECKBOX"
	FieldTypeRadio           FieldType = "RADIO"
	FieldTypeAttachment      FieldType = "ATTACHMENT"
	FieldTypeAddress         FieldType = "ADDRESS"
	FieldTypePhone           FieldType = "PHONE"
	FieldTypeEmail           FieldType = "EMAIL"
	FieldTypeSwitch          FieldType = "SWITCH"
	FieldTypeNote            FieldType = "NOTE"
	FieldTypeSignature       FieldType = "SIGNATURE"
)

// Valid reports whether t is a known custom field type.
func (t FieldType) Valid() bool {
	switch t {
	case FieldTypeText, FieldTypeNumber, FieldTypeSelect, FieldTypeDate,
		FieldTypeTime, FieldTypeDateTime, FieldTypeDateRangePicker,
		FieldTypeRangePicker, FieldTypeCheckbox, FieldTypeRadio,
		FieldTypeAttachment, FieldTypeAddress, FieldTypePhone, FieldTypeEmail,
		FieldTypeSwitch, FieldTypeNote, FieldTypeSignature:
		return true
	}
	return false
}

// requiredExtraConfig names the ExtraData key a type cannot be created without,
// mirroring the switch in the legacy create command. Types absent from the map
// carry no mandatory configuration.
var requiredExtraConfig = map[FieldType]string{
	FieldTypeSelect:      "selectConfig",
	FieldTypeRangePicker: "numberConfig",
	FieldTypeCheckbox:    "checkboxConfig",
	FieldTypeRadio:       "radioConfig",
}

// CustomField is a per-org user-defined form field definition, shared by the
// WMS and TMS domains.
type CustomField struct {
	ID          string
	OrgID       string
	Name        string
	Type        FieldType
	ExtraData   *[]byte
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CreatedByID *string
	UpdatedByID *string
	DeletedAt   *time.Time
	Version     int32
}

// NewCustomField builds a fresh CustomField aggregate.
// Version is DB-managed (DEFAULT 1 on insert) and read back from the row.
func NewCustomField(orgID string, in CreateCustomFieldInput, actorID string) (CustomField, error) {
	if !in.Type.Valid() {
		return CustomField{}, errs.NewValidationError("CUSTOM_FIELD_INVALID_TYPE", "unknown custom field type", nil)
	}
	if in.Name == "" {
		return CustomField{}, errs.NewValidationError("CUSTOM_FIELD_NAME_REQUIRED", "custom field name is required", nil)
	}
	if err := ValidateExtraData(in.Type, in.ExtraData); err != nil {
		return CustomField{}, err
	}

	now := time.Now().UTC()
	return CustomField{
		ID:          idutil.Uuidv7(),
		OrgID:       orgID,
		Name:        in.Name,
		Type:        in.Type,
		ExtraData:   in.ExtraData,
		CreatedByID: &actorID,
		UpdatedByID: &actorID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// ValidateExtraData enforces that a type which needs configuration got it.
// ExtraData is schema-less by design in both legacy services, so only the
// presence of the required key is checked — never its shape.
func ValidateExtraData(t FieldType, extra *[]byte) error {
	key, required := requiredExtraConfig[t]
	if !required {
		return nil
	}
	if extra == nil || len(*extra) == 0 {
		return errs.NewValidationError("CUSTOM_FIELD_MISSING_CONFIG", "custom field type requires "+key, nil)
	}

	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(*extra, &decoded); err != nil {
		return errs.NewValidationError("CUSTOM_FIELD_INVALID_CONFIG", "extra data is not a JSON object", nil)
	}
	if raw, ok := decoded[key]; !ok || len(raw) == 0 || string(raw) == "null" {
		return errs.NewValidationError("CUSTOM_FIELD_MISSING_CONFIG", "custom field type requires "+key, nil)
	}
	return nil
}

// UpdateOptions rewrites a SELECT field's option list. Only SELECT fields are
// editable: changing e.g. a NUMBER field's min/max after documents already
// carry values would invalidate them.
func (f *CustomField) UpdateOptions(extra *[]byte) error {
	if f.Type != FieldTypeSelect {
		return errs.NewValidationError(
			"CUSTOM_FIELD_NOT_EDITABLE",
			"only SELECT custom fields can be updated",
			nil,
		)
	}
	if err := ValidateExtraData(f.Type, extra); err != nil {
		return err
	}
	f.ExtraData = extra
	return nil
}

func (f *CustomField) SoftDelete() {
	now := time.Now().UTC()
	f.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (f *CustomField) MarkUpdated(actorID string) {
	f.UpdatedAt = time.Now().UTC()
	f.UpdatedByID = &actorID
}
