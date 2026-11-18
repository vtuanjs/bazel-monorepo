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
func (l *Label) Update(in UpdateLabelInput) {
	l.Name = in.Name
	l.Color = in.Color
	l.Remark = in.Remark
}

// SoftDelete marks the label deleted and records who did it.
func (l *Label) SoftDelete() {
	now := time.Now().UTC()
	l.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (l *Label) MarkUpdated(actorID string) {
	l.UpdatedAt = time.Now().UTC()
	l.UpdatedByID = &actorID
}
