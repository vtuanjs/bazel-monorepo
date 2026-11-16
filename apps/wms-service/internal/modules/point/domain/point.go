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
func (p *Point) Update(in UpdatePointInput, actorID string) {
	p.Name = in.Name
	p.Latitude = in.Latitude
	p.Longitude = in.Longitude
	p.Address = in.Address
	p.Remark = in.Remark
	p.UpdatedByID = &actorID
}

// SoftDelete marks the point deleted and records who did it.
func (p *Point) SoftDelete(actorID string, now time.Time) {
	p.DeletedAt = &now
	p.UpdatedByID = &actorID
}
