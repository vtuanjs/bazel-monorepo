package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	invdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/repository/db"
)

// AtPoint returns current on-hand for each requested item with a per-location
// breakdown, reconstructed from the ledger (sum of signed deltas per location).
func (q *Query) AtPoint(ctx context.Context, orgID string, items []domain.ItemRefInput) ([]domain.InventoryAtPointOutput, error) {
	db := q.getDB(ctx)
	out := make([]domain.InventoryAtPointOutput, 0, len(items))
	for _, it := range items {
		rows, err := q.q.SumTransByLocation(ctx, db, invdb.SumTransByLocationParams{
			OrgID:       orgID,
			ItemCode:    it.No,
			PackageHuID: it.PackageHUID,
		})
		if err != nil {
			return nil, err
		}
		res := domain.InventoryAtPointOutput{No: it.No, PackageHUID: it.PackageHUID}
		res.Locations = make([]domain.LocationBreakdownOutput, len(rows))
		for i, row := range rows {
			b := sumRowToBreakdown(row)
			res.Locations[i] = b
			res.Quantity += b.Quantity
		}
		out = append(out, res)
	}
	return out, nil
}

// Total returns, per requested item, the on-hand total (from the ledger) plus
// the quantity still awaiting import (put-away).
func (q *Query) Total(ctx context.Context, orgID string, items []domain.ItemRefInput) ([]domain.InventoryTotalOutput, error) {
	db := q.getDB(ctx)

	waiting, err := q.WaitingImport(ctx, orgID, items)
	if err != nil {
		return nil, err
	}
	waitingByKey := make(map[string]float64, len(waiting))
	for _, w := range waiting {
		waitingByKey[w.No+"::"+w.PackageHUID] = w.Quantity
	}

	out := make([]domain.InventoryTotalOutput, 0, len(items))
	for _, it := range items {
		onHand, err := q.q.SumTransTotal(ctx, db, invdb.SumTransTotalParams{
			OrgID:       orgID,
			ItemCode:    it.No,
			PackageHuID: it.PackageHUID,
		})
		if err != nil {
			return nil, err
		}
		out = append(out, domain.InventoryTotalOutput{
			No:            it.No,
			PackageHUID:   it.PackageHUID,
			Quantity:      onHand.InexactFloat64(),
			WaitingImport: waitingByKey[it.No+"::"+it.PackageHUID],
		})
	}
	return out, nil
}

// WaitingImport returns the quantity of each item awaiting put-away (sum of
// incomplete receipt notes).
//
// TODO(wms-3.2): sum incomplete receipts once the receipt_note module lands.
// Until then there are no receipt documents, so every item's pending-import is 0.
func (q *Query) WaitingImport(ctx context.Context, orgID string, items []domain.ItemRefInput) ([]domain.InventoryWaitingOutput, error) {
	out := make([]domain.InventoryWaitingOutput, len(items))
	for i, it := range items {
		out[i] = domain.InventoryWaitingOutput{No: it.No, PackageHUID: it.PackageHUID}
	}
	return out, nil
}

// WaitingExport returns the quantity of each item awaiting outbound (sum of
// incomplete outbound orders).
//
// TODO(wms-4.1): sum incomplete outbound orders once the outbound_order module
// lands. Until then there are no outbound documents, so every item's pending-export is 0.
func (q *Query) WaitingExport(ctx context.Context, orgID string, items []domain.ItemRefInput) ([]domain.InventoryWaitingOutput, error) {
	out := make([]domain.InventoryWaitingOutput, len(items))
	for i, it := range items {
		out[i] = domain.InventoryWaitingOutput{No: it.No, PackageHUID: it.PackageHUID}
	}
	return out, nil
}

// TransferRequestStock lists the stock-master rows (on-hand > 0) available to
// build a transfer request, paginated and filtered by item/customer.
func (q *Query) TransferRequestStock(ctx context.Context, in domain.ListStockInput) ([]domain.InventoryStockOutput, int32, error) {
	return q.listStock(ctx, in)
}

// AdjustRequestStock lists the stock-master rows (on-hand > 0) available to build
// an adjust request. Uses the same underlying stock query as transfer.
func (q *Query) AdjustRequestStock(ctx context.Context, in domain.ListStockInput) ([]domain.InventoryStockOutput, int32, error) {
	return q.listStock(ctx, in)
}

func (q *Query) listStock(ctx context.Context, in domain.ListStockInput) ([]domain.InventoryStockOutput, int32, error) {
	db := q.getDB(ctx)

	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	page := in.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	total, err := q.q.CountInventoryStock(ctx, db, invdb.CountInventoryStockParams{
		OrgID:      in.OrgID,
		ItemCode:   in.ItemCode,
		CustomerID: in.CustomerID,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListInventoryStock(ctx, db, invdb.ListInventoryStockParams{
		OrgID:      in.OrgID,
		ItemCode:   in.ItemCode,
		CustomerID: in.CustomerID,
		LimitVal:   limit,
		OffsetVal:  offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.InventoryStockOutput, len(rows))
	for i, row := range rows {
		out[i] = stockRowToOutput(row)
	}
	return out, int32(total), nil
}

// RecommendPickup returns FEFO-ordered pick locations for an item: each location
// holding on-hand stock, with its zone, earliest-expiry first.
func (q *Query) RecommendPickup(ctx context.Context, in domain.RecommendPickupInput) ([]domain.RecommendPickupOutput, error) {
	db := q.getDB(ctx)

	params := invdb.RecommendPickupLocationsParams{
		OrgID:       in.OrgID,
		ItemCode:    in.ItemCode,
		PackageHuID: in.PackageHUID,
	}
	if in.LocationCode != nil && *in.LocationCode != "" {
		params.LocationCode = in.LocationCode
	}

	rows, err := q.q.RecommendPickupLocations(ctx, db, params)
	if err != nil {
		return nil, err
	}
	out := make([]domain.RecommendPickupOutput, len(rows))
	for i, row := range rows {
		out[i] = pickupRowToOutput(row)
	}
	return out, nil
}

// RecommendPutawayByZone lists the locations of a zone with their current on-hand
// for an item, most-available first (candidate put-away slots).
func (q *Query) RecommendPutawayByZone(ctx context.Context, in domain.RecommendByZoneInput) ([]domain.RecommendZoneLocationOutput, error) {
	return q.recommendByZone(ctx, in)
}

// RecommendPicklistByZone lists the locations of a zone with their current on-hand
// for an item, most-available first (candidate pick slots).
func (q *Query) RecommendPicklistByZone(ctx context.Context, in domain.RecommendByZoneInput) ([]domain.RecommendZoneLocationOutput, error) {
	return q.recommendByZone(ctx, in)
}

func (q *Query) recommendByZone(ctx context.Context, in domain.RecommendByZoneInput) ([]domain.RecommendZoneLocationOutput, error) {
	db := q.getDB(ctx)
	rows, err := q.q.RecommendZoneLocations(ctx, db, invdb.RecommendZoneLocationsParams{
		OrgID:       in.OrgID,
		ZoneID:      in.ZoneID,
		ItemCode:    in.ItemCode,
		PackageHuID: in.PackageHUID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.RecommendZoneLocationOutput, len(rows))
	for i, row := range rows {
		out[i] = zoneRowToOutput(row)
	}
	return out, nil
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func bytesVal(p *[]byte) []byte {
	if p == nil {
		return nil
	}
	return *p
}

func sumRowToBreakdown(row invdb.SumTransByLocationRow) domain.LocationBreakdownOutput {
	return domain.LocationBreakdownOutput{
		LocationID:   deref(row.LocationID),
		LocationCode: deref(row.LocationCode),
		InventoryID:  deref(row.InventoryID),
		Quantity:     row.OnHand.InexactFloat64(),
		BatchNo:      deref(row.BatchNo),
		LotNo:        deref(row.LotNo),
		ExpiryDate:   row.ItemExpiryDate,
		ReceivedDate: row.ItemReceivedDate,
	}
}

func stockRowToOutput(row invdb.ListInventoryStockRow) domain.InventoryStockOutput {
	return domain.InventoryStockOutput{
		InventoryID:   row.ID,
		ItemCode:      deref(row.ItemCode),
		ItemName:      deref(row.ItemName),
		ItemPackageHU: bytesVal(row.ItemPackageHu),
		Quantity:      row.Quantity.InexactFloat64(),
		BatchNo:       deref(row.BatchNo),
		LotNo:         deref(row.LotNo),
		ExpiryDate:    row.ItemExpiryDate,
		ReceivedDate:  row.ItemReceivedDate,
	}
}

func pickupRowToOutput(row invdb.RecommendPickupLocationsRow) domain.RecommendPickupOutput {
	return domain.RecommendPickupOutput{
		InventoryID:  deref(row.InventoryID),
		LocationID:   deref(row.LocationID),
		LocationCode: deref(row.LocationCode),
		ZoneID:       row.ZoneID,
		ZoneCode:     row.ZoneCode,
		Quantity:     row.OnHand.InexactFloat64(),
		BatchNo:      deref(row.BatchNo),
		LotNo:        deref(row.LotNo),
		ExpiryDate:   row.ItemExpiryDate,
	}
}

func zoneRowToOutput(row invdb.RecommendZoneLocationsRow) domain.RecommendZoneLocationOutput {
	return domain.RecommendZoneLocationOutput{
		LocationID:   row.LocationID,
		LocationCode: row.LocationCode,
		Available:    row.Available.InexactFloat64(),
	}
}
