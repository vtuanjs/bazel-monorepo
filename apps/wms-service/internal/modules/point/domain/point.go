package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

type Point struct {
	ID          string
	OrgID       string
	Name        string
	Code        string
	Latitude    *float64
	Longitude   *float64
	Address     *string
	Remark      *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CreatedByID *string
	UpdatedByID *string
	DeletedAt   *time.Time
	Version     int32
}

// NewPoint builds a fresh Point aggregate.
// Version is DB-managed (DEFAULT 1 on insert) and read back from the row.
func NewPoint(orgID, name, code string, lat, lon *float64, address, remark *string, actorID string) Point {
	return Point{
		ID:          idutil.Uuidv7(),
		OrgID:       orgID,
		Name:        name,
		Code:        code,
		Latitude:    lat,
		Longitude:   lon,
		Address:     address,
		Remark:      remark,
		CreatedByID: &actorID,
		UpdatedByID: &actorID,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}

// Update replaces the editable field set; the code is immutable.
func (p *Point) Update(in UpdatePointInput) {
	p.Name = in.Name
	p.Latitude = in.Latitude
	p.Longitude = in.Longitude
	p.Address = in.Address
	p.Remark = in.Remark
}

// SoftDelete marks the point deleted and records who did it.
func (p *Point) SoftDelete() {
	now := time.Now().UTC()
	p.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (p *Point) MarkUpdated(actorID string) {
	p.UpdatedAt = time.Now().UTC()
	p.UpdatedByID = &actorID
}
