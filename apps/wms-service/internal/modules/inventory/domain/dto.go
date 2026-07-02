package domain

import "time"

// ItemRefInput identifies a stock item for calculation RPCs.
type ItemRefInput struct {
	No          string
	PackageHUID string
}

// LocationBreakdownOutput is a per-location slice of on-hand stock.
type LocationBreakdownOutput struct {
	LocationID   string
	LocationCode string
	InventoryID  string
	Quantity     float64
	BatchNo      string
	LotNo        string
	ExpiryDate   *time.Time
	ReceivedDate *time.Time
}

// InventoryAtPointOutput is current on-hand for one item with per-location breakdown.
type InventoryAtPointOutput struct {
	No          string
	PackageHUID string
	Quantity    float64
	Locations   []LocationBreakdownOutput
}

// InventoryTotalOutput is at-point plus waiting-import for one item.
type InventoryTotalOutput struct {
	No            string
	PackageHUID   string
	Quantity      float64
	WaitingImport float64
}

// InventoryWaitingOutput is a pending import/export quantity for one item.
type InventoryWaitingOutput struct {
	No          string
	PackageHUID string
	Quantity    float64
}

// ListStockInput narrows the transfer/adjust available-stock list.
type ListStockInput struct {
	OrgID        string
	ItemCode     *string
	LocationCode *string
	CustomerID   *string
	Page         int32
	Limit        int32
}

// InventoryStockOutput is a location-level stock row available for transfer/adjust.
type InventoryStockOutput struct {
	InventoryID   string
	ItemCode      string
	ItemName      string
	ItemPackageHU []byte
	Quantity      float64
	LocationID    string
	LocationCode  string
	BatchNo       string
	LotNo         string
	ExpiryDate    *time.Time
	ReceivedDate  *time.Time
}

// RecommendPickupInput asks for FEFO pick locations for one item.
type RecommendPickupInput struct {
	OrgID        string
	ItemCode     string
	PackageHUID  string
	LocationCode *string
	Quantity     float64
}

// RecommendPickupOutput is one recommended pick location (with zone context).
type RecommendPickupOutput struct {
	InventoryID  string
	LocationID   string
	LocationCode string
	ZoneID       string
	ZoneCode     string
	Quantity     float64
	BatchNo      string
	LotNo        string
	ExpiryDate   *time.Time
}

// RecommendByZoneInput asks for location recommendations within a zone.
type RecommendByZoneInput struct {
	OrgID       string
	ZoneID      string
	ItemCode    string
	PackageHUID string
}

// RecommendZoneLocationOutput is a recommended location within a zone.
type RecommendZoneLocationOutput struct {
	LocationID   string
	LocationCode string
	Available    float64
}
