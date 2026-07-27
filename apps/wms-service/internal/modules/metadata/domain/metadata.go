package domain

import (
	"strings"
	"time"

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

// NewMetadata builds a fresh user-created Metadata aggregate.
// Version is DB-managed (DEFAULT 1 on insert) and read back from the row.
func NewMetadata(orgID string, in CreateMetadataInput, no int32, actorID string) Metadata {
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
