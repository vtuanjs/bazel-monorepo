package usecase

import (
	"context"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	inbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// GetInboundOrder returns the inbound-order header only (no items) — the
// lightweight lookup used by list/detail-adjacent views.
func (q *Query) GetInboundOrder(ctx context.Context, id, orgID string) (*domain.InboundOrderOutput, error) {
	db := q.getDB(ctx)

	row, err := q.q.GetInboundOrderByID(ctx, db, inbounddb.GetInboundOrderByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("INBOUND_ORDER_NOT_FOUND", "inbound order not found", nil)
	}

	out := headerRowToOutput(*row)
	return &out, nil
}

// GetInboundOrderDetail returns the inbound-order header plus its line items.
func (q *Query) GetInboundOrderDetail(ctx context.Context, id, orgID string) (*domain.InboundOrderDetailOutput, error) {
	db := q.getDB(ctx)

	row, err := q.q.GetInboundOrderByID(ctx, db, inbounddb.GetInboundOrderByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("INBOUND_ORDER_NOT_FOUND", "inbound order not found", nil)
	}

	itemRows, err := q.q.ListInboundOrderItemsByParent(ctx, db, inbounddb.ListInboundOrderItemsByParentParams{
		OrgID:          orgID,
		InboundOrderID: id,
	})
	if err != nil {
		return nil, err
	}

	items := make([]domain.InboundOrderItemOutput, len(itemRows))
	for i, ir := range itemRows {
		items[i] = itemRowToOutput(ir)
	}

	return &domain.InboundOrderDetailOutput{
		Header: headerRowToOutput(*row),
		Items:  items,
	}, nil
}

// ListInboundOrders returns a paginated, filtered list of inbound-order
// headers (no items — see GetInboundOrderDetail for a single order's items).
func (q *Query) ListInboundOrders(ctx context.Context, in domain.ListInboundOrdersInput) ([]domain.InboundOrderOutput, int32, error) {
	db := q.getDB(ctx)

	var wmsStatus *inbounddb.WmsStatusInbound
	if in.WMSStatus != nil {
		v := inbounddb.WmsStatusInbound(*in.WMSStatus)
		wmsStatus = &v
	}
	var source *inbounddb.OrderSource
	if in.Source != nil {
		v := inbounddb.OrderSource(*in.Source)
		source = &v
	}

	total, err := q.q.CountInboundOrders(ctx, db, inbounddb.CountInboundOrdersParams{
		OrgID:     in.OrgID,
		Search:    in.Search,
		WmsStatus: wmsStatus,
		Source:    source,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListInboundOrders(ctx, db, inbounddb.ListInboundOrdersParams{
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

	out := make([]domain.InboundOrderOutput, len(rows))
	for i, row := range rows {
		out[i] = headerRowToOutput(row)
	}
	return out, int32(total), nil
}

// CountInboundOrders returns the total count of inbound orders matching the
// given filter, applying the same WHERE clauses as ListInboundOrders.
func (q *Query) CountInboundOrders(ctx context.Context, in domain.ListInboundOrdersInput) (int32, error) {
	db := q.getDB(ctx)

	var wmsStatus *inbounddb.WmsStatusInbound
	if in.WMSStatus != nil {
		v := inbounddb.WmsStatusInbound(*in.WMSStatus)
		wmsStatus = &v
	}
	var source *inbounddb.OrderSource
	if in.Source != nil {
		v := inbounddb.OrderSource(*in.Source)
		source = &v
	}

	total, err := q.q.CountInboundOrders(ctx, db, inbounddb.CountInboundOrdersParams{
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
// callers may filter ListInboundOrders/CountInboundOrders by. This is a
// simplification for this task's scope — it does not query the DB for
// distinct values actually in use.
func (q *Query) FilteringOptions(_ context.Context) ([]string, []string) {
	statuses := inbounddb.AllWmsStatusInboundValues()
	sources := inbounddb.AllOrderSourceValues()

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

func headerRowToOutput(row inbounddb.InboundOrder) domain.InboundOrderOutput {
	var qc string
	if row.QcStatus != nil {
		qc = string(*row.QcStatus)
	}
	return domain.InboundOrderOutput{
		ID:                     row.ID,
		OrgID:                  row.OrgID,
		Code:                   row.Code,
		WarehouseCode:          row.WarehouseCode,
		Warehouse:              row.Warehouse,
		Transporter:            row.Transporter,
		Transportation:         row.Transportation,
		General:                row.General,
		TotalCount:             derefBytesDB(row.TotalCount),
		TotalGrossWeight:       decInexactDB(row.TotalGrossWeight),
		TotalVolume:            decInexactDB(row.TotalVolume),
		TotalValue:             decInexactDB(row.TotalValue),
		Remark:                 val.DerefStr(row.Remark),
		WMSStatus:              string(row.WmsStatus),
		QCStatus:               qc,
		Source:                 string(row.Source),
		RefOMS:                 derefBytesDB(row.RefOms),
		AllowCreateReceiptNote: val.DerefBool(row.AllowCreateReceiptNote),
		CreatedAt:              row.CreatedAt,
		UpdatedAt:              row.UpdatedAt,
		Version:                row.Version,
	}
}

func itemRowToOutput(row inbounddb.InboundOrderItem) domain.InboundOrderItemOutput {
	var shelfLife int32
	if row.ShelfLife != nil {
		shelfLife = *row.ShelfLife
	}
	return domain.InboundOrderItemOutput{
		ID:               row.ID,
		OrgID:            row.OrgID,
		InboundOrderID:   row.InboundOrderID,
		Seq:              row.Seq,
		BatchNo:          val.DerefStr(row.BatchNo),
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
