package domain

import "time"

// ── CustomField ───────────────────────────────────────────────────────

type CreateCustomFieldInput struct {
	OrgID     string
	Name      string
	Type      FieldType
	ExtraData *[]byte
}

// UpdateCustomFieldInput only carries ExtraData: the legacy update command
// rewrote nothing else, and refused any type but SELECT.
type UpdateCustomFieldInput struct {
	ID        string
	OrgID     string
	ExtraData *[]byte
	Version   int32
}

type DeleteCustomFieldInput struct {
	ID      string
	OrgID   string
	Version int32
}

type ListCustomFieldsInput struct {
	OrgID  string
	Search string
	Type   *FieldType
	Limit  int32
	Offset int32
}

type AllCustomFieldsInput struct {
	OrgID  string
	Search string
	Type   *FieldType
}

type UniqueCustomFieldInput struct {
	OrgID string
	Name  string
	Type  FieldType
}

type AllUnmappedCustomFieldsInput struct {
	OrgID       string
	Entity      Entity
	MappingType MappingType
}

type CustomFieldOutput struct {
	ID        string
	OrgID     string
	Name      string
	Type      string
	ExtraData []byte
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int32
}

func ToCustomFieldOutput(f *CustomField) *CustomFieldOutput {
	if f == nil {
		return nil
	}
	out := CustomFieldOutput{
		ID:        f.ID,
		OrgID:     f.OrgID,
		Name:      f.Name,
		Type:      string(f.Type),
		CreatedAt: f.CreatedAt,
		UpdatedAt: f.UpdatedAt,
		Version:   f.Version,
	}
	if f.ExtraData != nil {
		out.ExtraData = *f.ExtraData
	}
	return &out
}

// ── CustomFieldMapping ────────────────────────────────────────────────

type CreateCustomFieldMappingInput struct {
	OrgID         string
	Entity        Entity
	Type          MappingType
	CustomFieldID string
	DisplayRules  DisplayRules
}

type UpdateCustomFieldMappingInput struct {
	ID           string
	OrgID        string
	DisplayRules DisplayRules
	Version      int32
}

type DeleteCustomFieldMappingInput struct {
	ID      string
	OrgID   string
	Version int32
}

// ResortCustomFieldMappingInput moves ID so it sits immediately before Next in
// the display order. An empty Next moves it to the tail.
type ResortCustomFieldMappingInput struct {
	ID    string
	OrgID string
	Next  string
}

type AllCustomFieldMappingsInput struct {
	OrgID      string
	Entity     Entity
	Type       *MappingType
	Search     string
	MobileOnly bool
}

// SyncCustomFieldSnapshotInput refreshes the denormalised custom-field copy on
// every mapping referencing CustomFieldID.
type SyncCustomFieldSnapshotInput struct {
	OrgID         string
	CustomFieldID string
	Name          string
	Type          FieldType
	ExtraData     *[]byte
	ActorID       string
}

type CustomFieldMappingOutput struct {
	ID                    string
	OrgID                 string
	Entity                string
	Type                  string
	CustomFieldID         string
	CustomFieldName       string
	CustomFieldType       string
	CustomFieldExtraData  []byte
	DisplayName           string
	DisplayOnWeb          bool
	DisplayOnMobile       bool
	IsAllowMobileModified bool
	IsDisplayOnDocument   bool
	Required              bool
	IsHead                bool
	Next                  string
	CreatedAt             time.Time
	UpdatedAt             time.Time
	Version               int32
}

func ToCustomFieldMappingOutput(m *CustomFieldMapping) *CustomFieldMappingOutput {
	if m == nil {
		return nil
	}
	out := CustomFieldMappingOutput{
		ID:                    m.ID,
		OrgID:                 m.OrgID,
		Entity:                string(m.Entity),
		Type:                  string(m.Type),
		CustomFieldID:         m.CustomFieldID,
		CustomFieldName:       m.CustomFieldName,
		CustomFieldType:       string(m.CustomFieldType),
		DisplayName:           m.DisplayName,
		DisplayOnWeb:          m.DisplayOnWeb,
		DisplayOnMobile:       m.DisplayOnMobile,
		IsAllowMobileModified: m.IsAllowMobileModified,
		IsDisplayOnDocument:   m.IsDisplayOnDocument,
		Required:              m.Required,
		IsHead:                m.IsHead,
		CreatedAt:             m.CreatedAt,
		UpdatedAt:             m.UpdatedAt,
		Version:               m.Version,
	}
	if m.CustomFieldExtraData != nil {
		out.CustomFieldExtraData = *m.CustomFieldExtraData
	}
	if m.Next != nil {
		out.Next = *m.Next
	}
	return &out
}
