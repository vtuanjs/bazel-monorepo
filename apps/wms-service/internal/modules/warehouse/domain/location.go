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
