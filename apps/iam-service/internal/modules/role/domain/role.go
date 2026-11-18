package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

type Role struct {
	ID          string
	Name        string
	AppID       string
	Description string
	CreatedByID string
	UpdatedByID string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	Version     int32
}

// New builds a fresh aggregate. Version is intentionally not set here — it is
// DB-managed (DEFAULT 0 on insert, incremented by the version-guarded update)
// and read back from the row.
func New(name, appID, description string) Role {
	return Role{
		ID:          idutil.Uuidv7(),
		Name:        name,
		AppID:       appID,
		Description: description,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
		DeletedAt:   nil,
	}
}

// Create builds a new role on behalf of actorID, who is recorded as both
// creator and last updater.
func Create(in CreateInput, actorID string) Role {
	r := New(in.Name, in.AppID, in.Description)
	r.CreatedByID = actorID
	r.UpdatedByID = actorID
	return r
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the UPDATE query.
func (r *Role) MarkUpdated(actorID string) {
	r.UpdatedAt = time.Now().UTC()
	r.UpdatedByID = actorID
}

// Update applies the mutable fields of in; AppID is immutable.
func (r *Role) Update(in UpdateInput) {
	r.Name = in.Name
	r.Description = in.Description
}

func (r *Role) SoftDelete() {
	now := time.Now().UTC()
	r.DeletedAt = &now
}
