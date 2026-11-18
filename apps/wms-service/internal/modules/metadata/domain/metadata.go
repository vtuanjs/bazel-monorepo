package domain

import (
	"strings"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// Type is a metadata_type enum value. Values keep their legacy PascalCase
// spelling so existing API clients and migrated data stay compatible.
type Type string

const (
	TypeProductUOM    Type = "ProductUOM"
	TypeProductType   Type = "ProductType"
	TypeWarehouseType Type = "WarehouseType"
	TypeLabel         Type = "Label"
	TypeComboUOM      Type = "ComboUOM"
	TypeVehicleType   Type = "VehicleType"
)

// Valid reports whether t is a known metadata type.
func (t Type) Valid() bool {
	switch t {
	case TypeProductUOM, TypeProductType, TypeWarehouseType, TypeLabel, TypeComboUOM, TypeVehicleType:
		return true
	}
	return false
}

// Metadata is a per-org reference-data entry shared by the OMS, WMS and TMS
// domains.
type Metadata struct {
	ID          string
	OrgID       string
	Vi          string
	En          string
	Type        Type
	System      bool
	Abr         *string
	Priority    *int32
	Group       *string
	No          int32
	Extra       *[]byte
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CreatedByID *string
	UpdatedByID *string
	DeletedAt   *time.Time
	Version     int32
}

// userNoOffset matches the legacy pipeline, which minted user-created entries
// as `counter + 1000` to keep them above the seeded system rows.
const userNoOffset = 1000

// Validate rejects a create request before any sequence number is consumed.
func (in CreateMetadataInput) Validate() error {
	if !in.Type.Valid() {
		return errs.NewValidationError("METADATA_INVALID_TYPE", "unknown metadata type", nil)
	}
	return nil
}

// NewMetadata builds a fresh user-created Metadata aggregate. seq is the
// per-type counter value; the display number is offset above system rows.
// Version is DB-managed (DEFAULT 1 on insert) and read back from the row.
func NewMetadata(orgID string, in CreateMetadataInput, seq int32, actorID string) Metadata {
	no := seq + userNoOffset
	vi, en := normalizeNames(in.Type, in.Vi, in.En)
	return Metadata{
		ID:          idutil.Uuidv7(),
		OrgID:       orgID,
		Vi:          vi,
		En:          en,
		Type:        in.Type,
		System:      false,
		Abr:         in.Abr,
		Priority:    in.Priority,
		Group:       in.Group,
		No:          no,
		Extra:       in.Extra,
		CreatedByID: &actorID,
		UpdatedByID: &actorID,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}

// normalizeNames lower-cases unit-of-measure names, matching the legacy
// create/update pipelines (ProductUOM names are compared case-insensitively).
func normalizeNames(t Type, vi, en string) (string, string) {
	if t == TypeProductUOM {
		return strings.ToLower(vi), strings.ToLower(en)
	}
	return vi, en
}

// NewSystemMetadata builds one seeded, read-only reference-data row. An empty
// abr leaves Abr unset.
func NewSystemMetadata(orgID string, t Type, no int32, vi, en, abr, actorID string) Metadata {
	m := Metadata{
		ID:          idutil.Uuidv7(),
		OrgID:       orgID,
		Vi:          vi,
		En:          en,
		Type:        t,
		System:      true,
		No:          no,
		CreatedByID: &actorID,
		UpdatedByID: &actorID,
	}
	if abr != "" {
		m.Abr = &abr
	}
	return m
}

// InUseFunc reports whether products reference the entry. The domain calls it
// lazily, only once the cheaper rules have passed, so the lookup is skipped
// for system rows.
type InUseFunc func() (bool, error)

// ensureMutable rejects system rows and entries products already reference;
// verb ("modified"/"deleted") completes the error messages.
func (m *Metadata) ensureMutable(inUse InUseFunc, verb string) error {
	// Seeded reference data is not editable (legacy: PermissionDeniedError).
	if m.System {
		return errs.NewForbiddenError("METADATA_SYSTEM_READONLY", "system metadata cannot be "+verb, nil)
	}
	used, err := inUse()
	if err != nil {
		return err
	}
	if used {
		return errs.NewForbiddenError("METADATA_IN_USE", "metadata is referenced by a product and cannot be "+verb, nil)
	}
	return nil
}

// Update applies an UpdateMetadataInput. System rows are read-only, and
// renaming an entry that products already reference would orphan them.
func (m *Metadata) Update(in UpdateMetadataInput, inUse InUseFunc) error {
	if err := m.ensureMutable(inUse, "modified"); err != nil {
		return err
	}
	m.Vi, m.En = normalizeNames(m.Type, in.Vi, in.En)
	m.Abr = in.Abr
	m.Priority = in.Priority
	m.Group = in.Group
	m.Extra = in.Extra
	return nil
}

// SoftDelete marks the entry deleted under the same rules as Update.
func (m *Metadata) SoftDelete(inUse InUseFunc) error {
	if err := m.ensureMutable(inUse, "deleted"); err != nil {
		return err
	}
	now := time.Now().UTC()
	m.DeletedAt = &now
	return nil
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (m *Metadata) MarkUpdated(actorID string) {
	m.UpdatedAt = time.Now().UTC()
	m.UpdatedByID = &actorID
}
