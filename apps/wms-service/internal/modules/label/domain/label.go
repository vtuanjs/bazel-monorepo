package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

type Label struct {
	ID          string
	OrgID       string
	Name        string
	Code        string
	Color       *string
	Remark      *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CreatedByID *string
	UpdatedByID *string
	DeletedAt   *time.Time
	Version     int32
}

// NewLabel builds a fresh Label aggregate.
// Version is DB-managed (DEFAULT 1 on insert) and read back from the row.
func NewLabel(orgID, name, code string, color, remark *string, actorID string) Label {
	return Label{
		ID:          idutil.Uuidv7(),
		OrgID:       orgID,
		Name:        name,
		Code:        code,
		Color:       color,
		Remark:      remark,
		CreatedByID: &actorID,
		UpdatedByID: &actorID,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}

// Update replaces the editable field set; the code is immutable.
func (l *Label) Update(in UpdateLabelInput, actorID string) {
	l.Name = in.Name
	l.Color = in.Color
	l.Remark = in.Remark
	l.UpdatedByID = &actorID
}

// SoftDelete marks the label deleted and records who did it.
func (l *Label) SoftDelete(actorID string, now time.Time) {
	l.DeletedAt = &now
	l.UpdatedByID = &actorID
}
