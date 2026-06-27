package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// UnitLoadStatus represents the lifecycle state of a unit load.
type UnitLoadStatus string

const (
	StatusDraft  UnitLoadStatus = "DRAFT"
	StatusActive UnitLoadStatus = "ACTIVE"
	StatusClosed UnitLoadStatus = "CLOSED"
)

// UnitLoad is the aggregate root for a grouping of inventory items.
// Items is stored and loaded as raw JSONB — callers marshal/unmarshal as needed.
type UnitLoad struct {
	ID          string
	OrgID       string
	Code        string
	Status      UnitLoadStatus
	Items       []byte
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	Version     int32
	CreatedByID *string
	UpdatedByID *string
}

// New builds a fresh UnitLoad aggregate ready for insertion.
// Version is intentionally not set here — it is DB-managed (DEFAULT 1 on insert,
// incremented by the version-guarded update) and read back from the row.
func New(orgID, code, actorID string) UnitLoad {
	now := time.Now().UTC()
	return UnitLoad{
		ID:          idutil.Uuidv7(),
		OrgID:       orgID,
		Code:        code,
		Status:      StatusDraft,
		CreatedAt:   now,
		UpdatedAt:   now,
		CreatedByID: &actorID,
		UpdatedByID: &actorID,
	}
}
