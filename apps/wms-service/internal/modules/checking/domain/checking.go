package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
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

// Create builds a checking recorded by an authenticated operator.
func Create(in CreateCheckingInput, code, actorID string) Checking {
	ch := NewChecking(in.OrgID, code)
	ch.CreatedByID = actorID
	ch.UpdatedByID = actorID
	ch.VehiclePlate = val.PtrStr(in.VehiclePlate)
	ch.DriverName = val.PtrStr(in.DriverName)
	ch.DriverPhone = val.PtrStr(in.DriverPhone)
	ch.DriverIDNo = val.PtrStr(in.DriverIDNo)
	ch.ScheduledAt = in.ScheduledAt
	ch.Remark = val.PtrStr(in.Remark)
	return ch
}

// RegisterDriver builds a checking from a public driver self-registration:
// no actor (created_by/updated_by stay empty) and no remark.
func RegisterDriver(in RegisterDriverInput, code string) Checking {
	ch := NewChecking(in.OrgID, code)
	ch.VehiclePlate = val.PtrStr(in.VehiclePlate)
	ch.DriverName = val.PtrStr(in.DriverName)
	ch.DriverPhone = val.PtrStr(in.DriverPhone)
	ch.DriverIDNo = val.PtrStr(in.DriverIDNo)
	ch.ScheduledAt = in.ScheduledAt
	return ch
}

// Update replaces the editable field set, including the status; the code is
// immutable. Attachments are replaced by the caller.
func (c *Checking) Update(in UpdateCheckingInput) {
	c.Status = in.Status
	c.VehiclePlate = val.PtrStr(in.VehiclePlate)
	c.DriverName = val.PtrStr(in.DriverName)
	c.DriverPhone = val.PtrStr(in.DriverPhone)
	c.DriverIDNo = val.PtrStr(in.DriverIDNo)
	c.ScheduledAt = in.ScheduledAt
	c.CheckedAt = in.CheckedAt
	c.Remark = val.PtrStr(in.Remark)
}

// SoftDelete marks the checking deleted and records who did it.
func (c *Checking) SoftDelete() {
	now := time.Now().UTC()
	c.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (c *Checking) MarkUpdated(actorID string) {
	c.UpdatedAt = time.Now().UTC()
	c.UpdatedByID = actorID
}
