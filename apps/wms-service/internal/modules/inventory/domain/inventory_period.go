package domain

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// InventoryPeriodLocation is a per-location slice of the daily snapshot.
type InventoryPeriodLocation struct {
	LocationID   string          `json:"locationId"`
	LocationCode string          `json:"locationCode"`
	Quantity     decimal.Decimal `json:"quantity"`
	ExpiryDate   *time.Time      `json:"expiryDate,omitempty"`
	InventoryID  string          `json:"inventoryId"`
	ReceivedDate *time.Time      `json:"receivedDate,omitempty"`
	BatchNo      string          `json:"batchNo,omitempty"`
	LotNo        string          `json:"lotNo,omitempty"`
}

// InventoryPeriod is a per-item, per-period (daily) closing-stock snapshot so
// reports don't re-sum the whole ledger. One row per item+package+period,
// written once/day via upsert.
type InventoryPeriod struct {
	ID             string
	OrgID          string
	StartPeriod    *time.Time
	EndPeriod      *time.Time
	CustomerID     *string
	CustomerCode   *string
	ItemCode       *string
	ItemPackageHU  []byte
	Period         string
	ImportInPeriod *decimal.Decimal
	ExportInPeriod *decimal.Decimal
	StartStock     *decimal.Decimal
	EndStock       *decimal.Decimal
	Locations      []byte
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
	Version        int32
	CreatedByID    *string
	UpdatedByID    *string
}

// UpsertInventoryPeriodInput carries the computed snapshot for one item+period.
type UpsertInventoryPeriodInput struct {
	OrgID          string
	StartPeriod    *time.Time
	EndPeriod      *time.Time
	CustomerID     string
	CustomerCode   string
	ItemCode       string
	ItemPackageHU  []byte
	Period         string
	ImportInPeriod decimal.Decimal
	ExportInPeriod decimal.Decimal
	EndStock       decimal.Decimal
	Locations      []byte
}

// NewInventoryPeriod builds a snapshot row from the input, computing the opening
// balance startStock = endStock − importInPeriod + exportInPeriod.
func NewInventoryPeriod(in UpsertInventoryPeriodInput, actorID string) InventoryPeriod {
	now := time.Now().UTC()
	startStock := in.EndStock.Sub(in.ImportInPeriod).Add(in.ExportInPeriod)
	return InventoryPeriod{
		ID:             idutil.Uuidv7(),
		OrgID:          in.OrgID,
		StartPeriod:    in.StartPeriod,
		EndPeriod:      in.EndPeriod,
		CustomerID:     strPtr(in.CustomerID),
		CustomerCode:   strPtr(in.CustomerCode),
		ItemCode:       strPtr(in.ItemCode),
		ItemPackageHU:  in.ItemPackageHU,
		Period:         in.Period,
		ImportInPeriod: decPtr(in.ImportInPeriod),
		ExportInPeriod: decPtr(in.ExportInPeriod),
		StartStock:     decPtr(startStock),
		EndStock:       decPtr(in.EndStock),
		Locations:      in.Locations,
		CreatedAt:      now,
		UpdatedAt:      now,
		CreatedByID:    &actorID,
		UpdatedByID:    &actorID,
	}
}
