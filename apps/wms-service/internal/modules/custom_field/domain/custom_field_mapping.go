package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// MappingType is a custom_field_mapping_type enum value (legacy WMS
// `ECustomFieldMappingType`). TMS never modelled it — every TMS mapping is a
// plain FIELD — so FIELD is the default.
type MappingType string

const (
	MappingTypeField     MappingType = "FIELD"
	MappingTypeSignature MappingType = "SIGNATURE"
)

// Valid reports whether t is a known mapping type.
func (t MappingType) Valid() bool {
	return t == MappingTypeField || t == MappingTypeSignature
}

// Entity is a custom_field_entity enum value: the document a mapping attaches
// its fields to. The set is the union of the legacy WMS and TMS `EEntity`
// enums, values kept verbatim.
type Entity string

const (
	// WMS documents.
	EntityReceiptNote  Entity = "ReceiptNote"
	EntityPutAwayNote  Entity = "PutAwayNote"
	EntityPicklist     Entity = "Picklist"
	EntityDeliveryNote Entity = "DeliveryNote"
	// TMS aggregates.
	EntityPartner  Entity = "Partner"
	EntityDriver   Entity = "Driver"
	EntityTruck    Entity = "Truck"
	EntityOrder    Entity = "Order"
	EntityShipment Entity = "Shipment"
	EntitySubOrder Entity = "SubOrder"
)

// Valid reports whether e is a known entity.
func (e Entity) Valid() bool {
	switch e {
	case EntityReceiptNote, EntityPutAwayNote, EntityPicklist, EntityDeliveryNote,
		EntityPartner, EntityDriver, EntityTruck, EntityOrder, EntityShipment, EntitySubOrder:
		return true
	}
	return false
}

// CustomFieldMapping attaches a CustomField to one entity and carries that
// attachment's display rules plus its position in the entity's display order.
//
// IsHead/Next form a singly-linked list per (OrgID, Entity, Type): exactly one
// row is the head and Next points at the following row (nil on the tail). The
// CustomField* fields are a denormalised snapshot of the referenced definition
// (legacy embedded `customField: RefCustomField`).
type CustomFieldMapping struct {
	ID                    string
	OrgID                 string
	Entity                Entity
	Type                  MappingType
	CustomFieldID         string
	CustomFieldName       string
	CustomFieldType       FieldType
	CustomFieldExtraData  *[]byte
	DisplayName           string
	DisplayOnWeb          bool
	DisplayOnMobile       bool
	IsAllowMobileModified bool
	IsDisplayOnDocument   bool
	Required              bool
	IsHead                bool
	Next                  *string
	CreatedAt             time.Time
	UpdatedAt             time.Time
	CreatedByID           *string
	UpdatedByID           *string
	DeletedAt             *time.Time
	Version               int32
}

// DisplayRules are the mutable presentation flags a mapping carries. Create and
// update validate and normalise them identically, so they travel together.
type DisplayRules struct {
	DisplayName           string
	DisplayOnWeb          bool
	DisplayOnMobile       bool
	IsAllowMobileModified bool
	IsDisplayOnDocument   bool
	Required              bool
}

// NewCustomFieldMapping builds a fresh mapping for field. The caller links it
// into the display order afterwards; a brand-new mapping is always appended, so
// it starts detached (IsHead false, Next nil).
func NewCustomFieldMapping(orgID string, in CreateCustomFieldMappingInput, field CustomField, actorID string) (CustomFieldMapping, error) {
	if !in.Entity.Valid() {
		return CustomFieldMapping{}, errs.NewValidationError("CUSTOM_FIELD_MAPPING_INVALID_ENTITY", "unknown entity", nil)
	}
	mappingType := in.Type
	if mappingType == "" {
		mappingType = MappingTypeField
	}
	if !mappingType.Valid() {
		return CustomFieldMapping{}, errs.NewValidationError("CUSTOM_FIELD_MAPPING_INVALID_TYPE", "unknown mapping type", nil)
	}
	if err := validateSignaturePairing(mappingType, field.Type); err != nil {
		return CustomFieldMapping{}, err
	}

	rules, err := NormalizeDisplayRules(mappingType, in.DisplayRules)
	if err != nil {
		return CustomFieldMapping{}, err
	}

	now := time.Now().UTC()
	return CustomFieldMapping{
		ID:                    idutil.Uuidv7(),
		OrgID:                 orgID,
		Entity:                in.Entity,
		Type:                  mappingType,
		CustomFieldID:         field.ID,
		CustomFieldName:       field.Name,
		CustomFieldType:       field.Type,
		CustomFieldExtraData:  field.ExtraData,
		DisplayName:           rules.DisplayName,
		DisplayOnWeb:          rules.DisplayOnWeb,
		DisplayOnMobile:       rules.DisplayOnMobile,
		IsAllowMobileModified: rules.IsAllowMobileModified,
		IsDisplayOnDocument:   rules.IsDisplayOnDocument,
		Required:              rules.Required,
		CreatedByID:           &actorID,
		UpdatedByID:           &actorID,
		CreatedAt:             now,
		UpdatedAt:             now,
	}, nil
}

// ApplyDisplayRules validates and writes new presentation flags onto m.
func (m *CustomFieldMapping) ApplyDisplayRules(rules DisplayRules) error {
	normalized, err := NormalizeDisplayRules(m.Type, rules)
	if err != nil {
		return err
	}
	m.DisplayName = normalized.DisplayName
	m.DisplayOnWeb = normalized.DisplayOnWeb
	m.DisplayOnMobile = normalized.DisplayOnMobile
	m.IsAllowMobileModified = normalized.IsAllowMobileModified
	m.IsDisplayOnDocument = normalized.IsDisplayOnDocument
	m.Required = normalized.Required
	return nil
}

// NormalizeDisplayRules rejects contradictory flag combinations and blanks the
// display flags a signature mapping may not carry.
//
// The two rejections are the legacy guard, verbatim: a field that is not shown
// on mobile cannot be mobile-editable, and a field that is not shown on the web
// cannot be required. Signature blanking is the legacy create-time behaviour,
// applied on update too — legacy only normalised on create, which let an update
// re-enable flags a signature mapping is not supposed to have.
func NormalizeDisplayRules(mappingType MappingType, rules DisplayRules) (DisplayRules, error) {
	if rules.DisplayName == "" {
		return DisplayRules{}, errs.NewValidationError("CUSTOM_FIELD_MAPPING_DISPLAY_NAME_REQUIRED", "display name is required", nil)
	}
	if !rules.DisplayOnMobile && rules.IsAllowMobileModified {
		return DisplayRules{}, errs.NewValidationError(
			"CUSTOM_FIELD_MAPPING_INVALID_MOBILE_RULES",
			"a field hidden on mobile cannot be mobile-editable",
			nil,
		)
	}
	if !rules.DisplayOnWeb && rules.Required {
		return DisplayRules{}, errs.NewValidationError(
			"CUSTOM_FIELD_MAPPING_INVALID_WEB_RULES",
			"a field hidden on the web cannot be required",
			nil,
		)
	}
	if mappingType == MappingTypeSignature {
		rules.DisplayOnWeb = false
		rules.DisplayOnMobile = false
		rules.IsAllowMobileModified = false
	}
	return rules, nil
}

// validateSignaturePairing enforces the legacy rule that SIGNATURE mappings and
// SIGNATURE fields only ever pair with each other.
func validateSignaturePairing(mappingType MappingType, fieldType FieldType) error {
	if (mappingType == MappingTypeSignature) != (fieldType == FieldTypeSignature) {
		return errs.NewValidationError(
			"CUSTOM_FIELD_MAPPING_SIGNATURE_MISMATCH",
			"a signature mapping requires a signature custom field, and vice versa",
			nil,
		)
	}
	return nil
}

// UpdateDisplayRules validates and applies new presentation flags, recording
// the actor. Entity, mapping type and referenced field stay immutable.
func (m *CustomFieldMapping) UpdateDisplayRules(rules DisplayRules) error {
	if err := m.ApplyDisplayRules(rules); err != nil {
		return err
	}
	return nil
}

// AppendAfter positions a detached mapping at the end of its list: with no
// existing tail it becomes the head. The tail's own `next` is rewritten by the
// caller.
func (m *CustomFieldMapping) AppendAfter(tail *CustomFieldMapping) {
	m.IsHead = tail == nil
}

// Relink rewrites m's list pointers. A nil isHead leaves IsHead alone; setNext
// distinguishes "set Next to next (possibly nil)" from "leave Next alone".
func (m *CustomFieldMapping) Relink(isHead *bool, next *string, setNext bool) {
	if isHead != nil {
		m.IsHead = *isHead
	}
	if setNext {
		m.Next = next
	}
}

// SoftDelete detaches m from its list and marks it deleted. Neighbours must be
// relinked by the caller first.
func (m *CustomFieldMapping) SoftDelete() {
	m.IsHead = false
	m.Next = nil
	now := time.Now().UTC()
	m.DeletedAt = &now
}

// ValidateMoveBefore rejects moving a mapping in front of itself.
func (m *CustomFieldMapping) ValidateMoveBefore(targetID string) error {
	if targetID == m.ID {
		return errs.NewValidationError("CUSTOM_FIELD_MAPPING_INVALID_TARGET", "a mapping cannot be moved before itself", nil)
	}
	return nil
}

// ValidateSameList rejects a resort target from another list: each (entity,
// mapping type) pair owns its own list, and splicing across two of them would
// corrupt both.
func (m *CustomFieldMapping) ValidateSameList(target CustomFieldMapping) error {
	if target.Entity != m.Entity || target.Type != m.Type {
		return errs.NewValidationError(
			"CUSTOM_FIELD_MAPPING_INVALID_TARGET",
			"the mapping to sort before belongs to a different entity or mapping type",
			nil,
		)
	}
	return nil
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (m *CustomFieldMapping) MarkUpdated(actorID string) {
	m.UpdatedAt = time.Now().UTC()
	m.UpdatedByID = &actorID
}
