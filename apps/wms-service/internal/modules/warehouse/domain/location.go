package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

type WarehouseLocation struct {
	ID              string
	OrgID           string
	WarehouseZoneID string
	Name            string
	Code            string
	RowNo           int32
	ColumnNo        int32
	LevelNo         int32
	Remark          *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	CreatedByID     *string
	UpdatedByID     *string
	DeletedAt       *time.Time
	Version         int32
}

func NewWarehouseLocation(orgID, zoneID, name, code string, row, col, level int32, remark *string, actorID string) WarehouseLocation {
	return WarehouseLocation{
		ID:              idutil.Uuidv7(),
		OrgID:           orgID,
		WarehouseZoneID: zoneID,
		Name:            name,
		Code:            code,
		RowNo:           row,
		ColumnNo:        col,
		LevelNo:         level,
		Remark:          remark,
		CreatedByID:     &actorID,
		UpdatedByID:     &actorID,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}
}

// Update applies the editable fields from in. An empty remark clears it.
func (wl *WarehouseLocation) Update(in UpdateWarehouseLocationInput) {
	wl.Name = in.Name
	wl.RowNo = in.RowNo
	wl.ColumnNo = in.ColumnNo
	wl.LevelNo = in.LevelNo
	wl.Remark = optionalRemark(in.Remark)
}

// SoftDelete marks the location deleted at now.
func (wl *WarehouseLocation) SoftDelete() {
	now := time.Now().UTC()
	wl.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (wl *WarehouseLocation) MarkUpdated(actorID string) {
	wl.UpdatedAt = time.Now().UTC()
	wl.UpdatedByID = &actorID
}
