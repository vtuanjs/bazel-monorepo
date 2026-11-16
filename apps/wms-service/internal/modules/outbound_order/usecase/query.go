package usecase

import (
	"context"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	outbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// GetOutboundOrder returns the outbound-order header with its line items —
// this proto has no separate "Detail" RPC (unlike inbound_order).
func (q *Query) GetOutboundOrder(ctx context.Context, id, orgID string) (*domain.OutboundOrderOutput, error) {
	db := q.getDB(ctx)

	row, err := q.q.GetOutboundOrderByID(ctx, db, outbounddb.GetOutboundOrderByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("OUTBOUND_ORDER_NOT_FOUND", "outbound order not found", nil)
	}

	itemRows, err := q.q.ListOutboundOrderItemsByParent(ctx, db, outbounddb.ListOutboundOrderItemsByParentParams{
		OrgID:           orgID,
		OutboundOrderID: id,
	})
	if err != nil {
		return nil, err
	}
	items := make([]domain.OutboundOrderItemOutput, len(itemRows))
	for i, ir := range itemRows {
		items[i] = itemRowToOutput(ir)
	}

	out := headerRowToOutput(*row, items)
	return &out, nil
}

// ListOutboundOrders returns a paginated, filtered list of outbound-order
// headers (no items — items are only loaded by GetOutboundOrder).
func (q *Query) ListOutboundOrders(ctx context.Context, in domain.ListOutboundOrdersInput) ([]domain.OutboundOrderOutput, int32, error) {
	db := q.getDB(ctx)

	wmsStatus, source := filterEnums(in)

	total, err := q.q.CountOutboundOrders(ctx, db, outbounddb.CountOutboundOrdersParams{
		OrgID:     in.OrgID,
		Search:    in.Search,
		WmsStatus: wmsStatus,
		Source:    source,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListOutboundOrders(ctx, db, outbounddb.ListOutboundOrdersParams{
		OrgID:     in.OrgID,
		Search:    in.Search,
		WmsStatus: wmsStatus,
		Source:    source,
		Lmt:       in.Limit,
		Off:       in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.OutboundOrderOutput, len(rows))
	for i, row := range rows {
		out[i] = headerRowToOutput(row, nil)
	}
	return out, int32(total), nil
}

// allOutboundOrdersLimit caps the unpaginated AllOutboundOrders list — any
// authenticated caller may use it (no fine-grained permission), so it must
// not be allowed to pull an unbounded result set.
const allOutboundOrdersLimit = 500

// AllOutboundOrders returns an unpaginated (capped) list of outbound-order
// headers using the same filters as ListOutboundOrders minus pagination —
// it delegates to the same query with a large fixed limit.
func (q *Query) AllOutboundOrders(ctx context.Context, in domain.ListOutboundOrdersInput) ([]domain.OutboundOrderOutput, error) {
	db := q.getDB(ctx)

	wmsStatus, source := filterEnums(in)

	rows, err := q.q.ListOutboundOrders(ctx, db, outbounddb.ListOutboundOrdersParams{
		OrgID:     in.OrgID,
		Search:    in.Search,
		WmsStatus: wmsStatus,
		Source:    source,
		Lmt:       allOutboundOrdersLimit,
		Off:       0,
	})
	if err != nil {
		return nil, err
	}

	out := make([]domain.OutboundOrderOutput, len(rows))
	for i, row := range rows {
		out[i] = headerRowToOutput(row, nil)
	}
	return out, nil
}

// CountOutboundOrders returns the total count of outbound orders matching
// the given filter, applying the same WHERE clauses as ListOutboundOrders.
func (q *Query) CountOutboundOrders(ctx context.Context, in domain.ListOutboundOrdersInput) (int32, error) {
	db := q.getDB(ctx)

	wmsStatus, source := filterEnums(in)

	total, err := q.q.CountOutboundOrders(ctx, db, outbounddb.CountOutboundOrdersParams{
		OrgID:     in.OrgID,
		Search:    in.Search,
		WmsStatus: wmsStatus,
		Source:    source,
	})
	if err != nil {
		return 0, err
	}
	return int32(total), nil
}

// FilteringOptions returns the static set of wms_status/source enum values
// callers may filter ListOutboundOrders/CountOutboundOrders by. This is a
// simplification for this task's scope — it does not query the DB for
// distinct values actually in use.
func (q *Query) FilteringOptions(_ context.Context) ([]string, []string) {
	statuses := outbounddb.AllWmsStatusOutboundValues()
	sources := outbounddb.AllOrderSourceValues()

	wmsStatuses := make([]string, len(statuses))
	for i, s := range statuses {
		wmsStatuses[i] = string(s)
	}
	orderSources := make([]string, len(sources))
	for i, s := range sources {
		orderSources[i] = string(s)
	}
	return wmsStatuses, orderSources
}

// ShippingCarriers returns the static third_party_logistic enum value list —
// no distinct-values-in-use query, same simplification as FilteringOptions.
// This enum isn't referenced by any table column (yet), so sqlc never
// generates a Go type for it — the values live in domain instead.
func (q *Query) ShippingCarriers(_ context.Context) []string {
	carriers := domain.AllThirdPartyLogisticValues()
	out := make([]string, len(carriers))
	for i, c := range carriers {
		out[i] = string(c)
	}
	return out
}

func filterEnums(in domain.ListOutboundOrdersInput) (*outbounddb.WmsStatusOutbound, *outbounddb.OrderSource) {
	var wmsStatus *outbounddb.WmsStatusOutbound
	if in.WMSStatus != nil {
		v := outbounddb.WmsStatusOutbound(*in.WMSStatus)
		wmsStatus = &v
	}
	var source *outbounddb.OrderSource
	if in.Source != nil {
		v := outbounddb.OrderSource(*in.Source)
		source = &v
	}
	return wmsStatus, source
}

func headerRowToOutput(row outbounddb.OutboundOrder, items []domain.OutboundOrderItemOutput) domain.OutboundOrderOutput {
	var typ string
	if row.Type != nil {
		typ = string(*row.Type)
	}
	var priority string
	if row.Priority != nil {
		priority = string(*row.Priority)
	}
	return domain.OutboundOrderOutput{
		ID:                  row.ID,
		OrgID:               row.OrgID,
		WarehouseCode:       row.WarehouseCode,
		Code:                row.Code,
		General:             row.General,
		TotalCount:          derefBytesDB(row.TotalCount),
		TotalGrossWeight:    decInexactDB(row.TotalGrossWeight),
		TotalValue:          decInexactDB(row.TotalValue),
		TotalVolume:         decInexactDB(row.TotalVolume),
		Remark:              val.DerefStr(row.Remark),
		WMSStatus:           string(row.WmsStatus),
		RefOMS:              derefBytesDB(row.RefOms),
		Source:              string(row.Source),
		AllowCreatePicklist: val.DerefBool(row.AllowCreatePicklist),
		OutboundLocation:    derefBytesDB(row.OutboundLocation),
		Type:                typ,
		Priority:            priority,
		PriorityNumber:      decInexactDB(row.PriorityNumber),
		Note:                val.DerefStr(row.Note),
		Transportation:      derefBytesDB(row.Transportation),
		TotalCOD:            decInexactDB(row.TotalCod),
		From:                derefBytesDB(row.From),
		To:                  derefBytesDB(row.To),
		ETA:                 row.Eta,
		ETD:                 row.Etd,
		Customer:            derefBytesDB(row.Customer),
		PicklistID:          val.DerefStr(row.PicklistID),
		PicklistNo:          val.DerefStr(row.PicklistNo),
		BatchOrder:          derefBytesDB(row.BatchOrder),
		BatchOrderID:        val.DerefStr(row.BatchOrderID),
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
		Version:             row.Version,
		Items:               items,
	}
}

func itemRowToOutput(row outbounddb.OutboundOrderItem) domain.OutboundOrderItemOutput {
	var shelfLife int32
	if row.ShelfLife != nil {
		shelfLife = *row.ShelfLife
	}
	var method string
	if row.OutboundMethod != nil {
		method = string(*row.OutboundMethod)
	}
	return domain.OutboundOrderItemOutput{
		ID:               row.ID,
		OrgID:            row.OrgID,
		OutboundOrderID:  row.OutboundOrderID,
		Seq:              row.Seq,
		OutboundMethod:   method,
		Code:             val.DerefStr(row.Code),
		Name:             val.DerefStr(row.Name),
		SKU:              val.DerefStr(row.Sku),
		Barcode:          val.DerefStr(row.Barcode),
		UOM:              derefBytesDB(row.Uom),
		PackageHU:        derefBytesDB(row.PackageHu),
		ItemCount:        decInexactDB(row.ItemCount),
		UnitValue:        decInexactDB(row.UnitValue),
		TotalValue:       decInexactDB(row.TotalValue),
		GrossWeight:      decInexactDB(row.GrossWeight),
		Volume:           decInexactDB(row.Volume),
		ProductionDate:   row.ProductionDate,
		ShelfLife:        shelfLife,
		ExpiryDate:       row.ExpiryDate,
		ProductDimension: derefBytesDB(row.ProductDimension),
		ProductType:      derefBytesDB(row.ProductType),
		Measure:          derefBytesDB(row.Measure),
	}
}

func derefBytesDB(b *[]byte) []byte {
	if b == nil {
		return nil
	}
	return *b
}

func decInexactDB(d *decimal.Decimal) float64 {
	if d == nil {
		return 0
	}
	return d.InexactFloat64()
}
