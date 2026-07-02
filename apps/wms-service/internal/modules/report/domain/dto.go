package domain

import "time"

// Filter narrows every report query: org scoping plus the optional
// item/customer/search/date-range/type/pagination knobs shared across RPCs.
// Not every field applies to every query (e.g. Search only applies to
// OnHand, Type only applies to Transaction) — unused fields are simply
// ignored by the query that doesn't need them.
type Filter struct {
	OrgID        string
	ItemCode     *string
	CustomerCode *string
	Search       *string
	Type         *string
	DateFrom     *time.Time
	DateTo       *time.Time
	Limit        int32
	Offset       int32
}

// OnHandOutput is one current stock-balance row (an `inventories` record).
type OnHandOutput struct {
	ID               string
	ItemCode         string
	ItemName         string
	ItemPackageHU    []byte
	BatchNo          string
	LotNo            string
	CustomerID       string
	CustomerCode     string
	Quantity         float64
	Volume           float64
	Weight           float64
	ItemExpiryDate   *time.Time
	ItemReceivedDate *time.Time
	RefID            string
	RefCode          string
}

// SummaryOutput aggregates on-hand totals for one item_code.
type SummaryOutput struct {
	ItemCode      string
	TotalQuantity float64
	TotalVolume   float64
	TotalWeight   float64
}

// TransactionOutput is one ledger entry (an `inventory_trans` record). Also
// used by ItemHistory, which is Transaction scoped to a single item_code.
type TransactionOutput struct {
	ID            string
	ItemCode      string
	Type          string
	Quantity      float64
	LocationCode  string
	RefCode       string
	TransactionID string
	CreatedAt     time.Time
}

// ExpiryDateOutput is an `inventories` row that has a non-null item_expiry_date.
type ExpiryDateOutput struct {
	ID               string
	ItemCode         string
	ItemName         string
	BatchNo          string
	LotNo            string
	Quantity         float64
	ItemExpiryDate   *time.Time
	ItemReceivedDate *time.Time
}

// StockInOutOutput aggregates ledger in/out quantities for one item_code.
type StockInOutOutput struct {
	ItemCode string
	TotalIn  float64
	TotalOut float64
}
