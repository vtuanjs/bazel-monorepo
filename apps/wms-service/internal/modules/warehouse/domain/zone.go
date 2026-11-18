package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

type WarehouseZone struct {
	ID           string
	OrgID        string
	Name         string
	Code         string
	Remark       *string
	TotalRows    int32
	TotalColumns int32
	TotalLevels  int32
	CreatedAt    time.Time
	UpdatedAt    time.Time
	CreatedByID  *string
	UpdatedByID  *string
	DeletedAt    *time.Time
	Version      int32
}

func NewWarehouseZone(orgID, name, code string, remark *string, rows, cols, levels int32, actorID string) WarehouseZone {
	return WarehouseZone{
		ID:           idutil.Uuidv7(),
		OrgID:        orgID,
		Name:         name,
		Code:         code,
		Remark:       remark,
		TotalRows:    rows,
		TotalColumns: cols,
		TotalLevels:  levels,
		CreatedByID:  &actorID,
		UpdatedByID:  &actorID,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
}

// Update applies the editable fields from in. An empty remark clears it.
func (wz *WarehouseZone) Update(in UpdateWarehouseZoneInput) {
	wz.Name = in.Name
	wz.TotalRows = in.TotalRows
	wz.TotalColumns = in.TotalColumns
	wz.TotalLevels = in.TotalLevels
	wz.Remark = optionalRemark(in.Remark)
}

// SoftDelete marks the zone deleted at now.
func (wz *WarehouseZone) SoftDelete() {
	now := time.Now().UTC()
	wz.DeletedAt = &now
}

// optionalRemark returns nil for an empty remark, otherwise a pointer to it.
func optionalRemark(remark string) *string {
	if remark == "" {
		return nil
	}
	return &remark
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (wz *WarehouseZone) MarkUpdated(actorID string) {
	wz.UpdatedAt = time.Now().UTC()
	wz.UpdatedByID = &actorID
}
