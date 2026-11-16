package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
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

// Update sets the status and items. The client's expected version must match
// the stored one: a stale edit is a ConflictError (not retried), unlike a
// concurrent write between read and UPDATE, which RetryUpdate retries.
func (ul *UnitLoad) Update(in UpdateUnitLoadInput, actorID string) error {
	if err := ul.checkVersion(in.Version); err != nil {
		return err
	}
	ul.Status = in.Status
	ul.Items = in.Items
	ul.UpdatedByID = &actorID
	return nil
}

// SoftDelete marks the unit load deleted if the client's expected version
// matches the stored one.
func (ul *UnitLoad) SoftDelete(actorID string, expectedVersion int32, now time.Time) error {
	if err := ul.checkVersion(expectedVersion); err != nil {
		return err
	}
	ul.DeletedAt = &now
	ul.UpdatedByID = &actorID
	return nil
}

func (ul *UnitLoad) checkVersion(expected int32) error {
	if ul.Version != expected {
		return errs.NewConflictError("UNIT_LOAD_VERSION_MISMATCH", "unit load has been modified, reload and try again", nil)
	}
	return nil
}
