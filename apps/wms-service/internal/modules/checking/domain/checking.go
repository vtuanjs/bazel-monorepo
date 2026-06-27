package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// CheckingStatus is the lifecycle status of a checking record.
type CheckingStatus string

const (
	StatusDraft    CheckingStatus = "DRAFT"
	StatusChecking CheckingStatus = "CHECKING"
	StatusApproved CheckingStatus = "APPROVED"
	StatusRejected CheckingStatus = "REJECTED"
)

// Checking represents a vehicle inbound gate-control record.
type Checking struct {
	ID           string
	OrgID        string
	Code         string
	Status       CheckingStatus
	VehiclePlate *string
	DriverName   *string
	DriverPhone  *string
	DriverIDNo   *string
	ScheduledAt  *time.Time
	CheckedAt    *time.Time
	Remark       *string
	CreatedByID  string
	UpdatedByID  string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
	Version      int32
}

// NewChecking builds a fresh Checking aggregate for the write path.
// Version is DB-managed (DEFAULT 1 on insert) and read back from the row.
func NewChecking(orgID, code string) Checking {
	return Checking{
		ID:        idutil.Uuidv7(),
		OrgID:     orgID,
		Code:      code,
		Status:    StatusDraft,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}
