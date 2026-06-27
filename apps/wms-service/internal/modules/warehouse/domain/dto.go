package domain

import "time"

// ── Zone DTOs ─────────────────────────────────────────────────────────────────

type CreateWarehouseZoneInput struct {
	OrgID        string
	Name         string
	Remark       string
	TotalRows    int32
	TotalColumns int32
	TotalLevels  int32
}

type UpdateWarehouseZoneInput struct {
	ID           string
	OrgID        string
	Name         string
	Remark       string
	TotalRows    int32
	TotalColumns int32
	TotalLevels  int32
	Version      int32
}

type DeleteWarehouseZoneInput struct {
	ID      string
	OrgID   string
	Version int32
}

type ListWarehouseZonesInput struct {
	OrgID  string
	Limit  int32
	Offset int32
}

type WarehouseZoneOutput struct {
	ID           string
	OrgID        string
	Name         string
	Code         string
	Remark       string
	TotalRows    int32
	TotalColumns int32
	TotalLevels  int32
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func ToZoneOutput(wz *WarehouseZone) *WarehouseZoneOutput {
	if wz == nil {
		return nil
	}
	remark := ""
	if wz.Remark != nil {
		remark = *wz.Remark
	}
	return &WarehouseZoneOutput{
		ID:           wz.ID,
		OrgID:        wz.OrgID,
		Name:         wz.Name,
		Code:         wz.Code,
		Remark:       remark,
		TotalRows:    wz.TotalRows,
		TotalColumns: wz.TotalColumns,
		TotalLevels:  wz.TotalLevels,
		CreatedAt:    wz.CreatedAt,
		UpdatedAt:    wz.UpdatedAt,
	}
}

// ── Location DTOs ─────────────────────────────────────────────────────────────

type CreateWarehouseLocationInput struct {
	OrgID           string
	WarehouseZoneID string
	Name            string
	RowNo           int32
	ColumnNo        int32
	LevelNo         int32
	Remark          string
}

type UpdateWarehouseLocationInput struct {
	ID       string
	OrgID    string
	Name     string
	RowNo    int32
	ColumnNo int32
	LevelNo  int32
	Remark   string
	Version  int32
}

type DeleteWarehouseLocationInput struct {
	ID      string
	OrgID   string
	Version int32
}

type ListWarehouseLocationsInput struct {
	OrgID           string
	WarehouseZoneID string
	Limit           int32
	Offset          int32
}

type WarehouseLocationOutput struct {
	ID              string
	OrgID           string
	WarehouseZoneID string
	Name            string
	Code            string
	RowNo           int32
	ColumnNo        int32
	LevelNo         int32
	Remark          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func ToLocationOutput(wl *WarehouseLocation) *WarehouseLocationOutput {
	if wl == nil {
		return nil
	}
	remark := ""
	if wl.Remark != nil {
		remark = *wl.Remark
	}
	return &WarehouseLocationOutput{
		ID:              wl.ID,
		OrgID:           wl.OrgID,
		WarehouseZoneID: wl.WarehouseZoneID,
		Name:            wl.Name,
		Code:            wl.Code,
		RowNo:           wl.RowNo,
		ColumnNo:        wl.ColumnNo,
		LevelNo:         wl.LevelNo,
		Remark:          remark,
		CreatedAt:       wl.CreatedAt,
		UpdatedAt:       wl.UpdatedAt,
	}
}
