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
