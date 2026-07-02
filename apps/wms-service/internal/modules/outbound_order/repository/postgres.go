package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	outbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type outboundOrderRepo struct {
	db database.Pool
	q  outbounddb.Querier
}

// NewPostgres builds the Postgres-backed OutboundOrderRepository.
func NewPostgres(db database.Pool) domain.OutboundOrderRepository {
	return &outboundOrderRepo{db: db, q: outbounddb.New()}
}

func (r *outboundOrderRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func headerToDomain(row outbounddb.OutboundOrder) domain.OutboundOrder {
	var typ *string
	if row.Type != nil {
		v := string(*row.Type)
		typ = &v
	}
	var priority *string
	if row.Priority != nil {
		v := string(*row.Priority)
		priority = &v
	}
	return domain.OutboundOrder{
		ID:                  row.ID,
		OrgID:               row.OrgID,
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
		CreatedByID:         row.CreatedByID,
		UpdatedByID:         row.UpdatedByID,
		DeletedAt:           row.DeletedAt,
		Version:             row.Version,
		WarehouseCode:       row.WarehouseCode,
		Code:                row.Code,
		General:             row.General,
		TotalCount:          row.TotalCount,
		TotalGrossWeight:    row.TotalGrossWeight,
		TotalValue:          row.TotalValue,
		TotalVolume:         row.TotalVolume,
		Remark:              row.Remark,
		WMSStatus:           domain.EOutboundStatus(row.WmsStatus),
		RefOMS:              row.RefOms,
		Source:              domain.EOrderSource(row.Source),
		AllowCreatePicklist: row.AllowCreatePicklist,
		OutboundLocation:    row.OutboundLocation,
		Type:                typ,
		Priority:            priority,
		PriorityNumber:      row.PriorityNumber,
		Note:                row.Note,
		Transportation:      row.Transportation,
		TotalCOD:            row.TotalCod,
		From:                row.From,
		To:                  row.To,
		ETA:                 row.Eta,
		ETD:                 row.Etd,
		Customer:            row.Customer,
		PicklistID:          row.PicklistID,
		PicklistNo:          row.PicklistNo,
		BatchOrder:          row.BatchOrder,
		BatchOrderID:        row.BatchOrderID,
	}
}

func itemToDomain(row outbounddb.OutboundOrderItem) domain.OutboundOrderItem {
	var method *string
	if row.OutboundMethod != nil {
		v := string(*row.OutboundMethod)
		method = &v
	}
	return domain.OutboundOrderItem{
		ID:               row.ID,
		OrgID:            row.OrgID,
		OutboundOrderID:  row.OutboundOrderID,
		Seq:              row.Seq,
		OutboundMethod:   method,
		Code:             row.Code,
		Name:             row.Name,
		SKU:              row.Sku,
		Barcode:          row.Barcode,
		UOM:              row.Uom,
		PackageHU:        row.PackageHu,
		ItemCount:        row.ItemCount,
		UnitValue:        row.UnitValue,
		TotalValue:       row.TotalValue,
		GrossWeight:      row.GrossWeight,
		Volume:           row.Volume,
		ProductionDate:   row.ProductionDate,
		ShelfLife:        row.ShelfLife,
		ExpiryDate:       row.ExpiryDate,
		ProductDimension: row.ProductDimension,
		ProductType:      row.ProductType,
		Measure:          row.Measure,
	}
}

func (r *outboundOrderRepo) GetOutboundOrderByID(ctx context.Context, id, orgID string) (*domain.OutboundOrder, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetOutboundOrderByID(ctx, db, outbounddb.GetOutboundOrderByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("OUTBOUND_ORDER_NOT_FOUND", "outbound order not found", nil)
	}
	result := headerToDomain(*row)
	return &result, nil
}

func (r *outboundOrderRepo) InsertOutboundOrder(ctx context.Context, o *domain.OutboundOrder) (*domain.OutboundOrder, error) {
	db := r.getDB(ctx)
	var typ *outbounddb.OrderType
	if o.Type != nil {
		v := outbounddb.OrderType(*o.Type)
		typ = &v
	}
	var priority *outbounddb.OrderPriority
	if o.Priority != nil {
		v := outbounddb.OrderPriority(*o.Priority)
		priority = &v
	}
	row, err := r.q.InsertOutboundOrder(ctx, db, outbounddb.InsertOutboundOrderParams{
		ID:                  o.ID,
		OrgID:               o.OrgID,
		Code:                o.Code,
		WarehouseCode:       o.WarehouseCode,
		General:             o.General,
		TotalCount:          o.TotalCount,
		TotalGrossWeight:    o.TotalGrossWeight,
		TotalValue:          o.TotalValue,
		TotalVolume:         o.TotalVolume,
		Remark:              o.Remark,
		WmsStatus:           outbounddb.WmsStatusOutbound(o.WMSStatus),
		RefOms:              o.RefOMS,
		Source:              outbounddb.OrderSource(o.Source),
		AllowCreatePicklist: o.AllowCreatePicklist,
		OutboundLocation:    o.OutboundLocation,
		Type:                typ,
		Priority:            priority,
		PriorityNumber:      o.PriorityNumber,
		Note:                o.Note,
		Transportation:      o.Transportation,
		TotalCod:            o.TotalCOD,
		FromRef:             o.From,
		ToRef:               o.To,
		Eta:                 o.ETA,
		Etd:                 o.ETD,
		Customer:            o.Customer,
		BatchOrder:          o.BatchOrder,
		BatchOrderID:        o.BatchOrderID,
		CreatedByID:         o.CreatedByID,
		UpdatedByID:         o.UpdatedByID,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("OUTBOUND_ORDER_ALREADY_EXISTS", "outbound order already exists in this org", nil)
		}
		return nil, err
	}
	result := headerToDomain(*row)
	return &result, nil
}

func (r *outboundOrderRepo) InsertOutboundOrderItems(ctx context.Context, items []domain.OutboundOrderItem) ([]domain.OutboundOrderItem, error) {
	db := r.getDB(ctx)
	out := make([]domain.OutboundOrderItem, 0, len(items))
	for i := range items {
		it := items[i]
		var method *outbounddb.OutboundMethod
		if it.OutboundMethod != nil {
			v := outbounddb.OutboundMethod(*it.OutboundMethod)
			method = &v
		}
		row, err := r.q.InsertOutboundOrderItem(ctx, db, outbounddb.InsertOutboundOrderItemParams{
			ID:               it.ID,
			OrgID:            it.OrgID,
			OutboundOrderID:  it.OutboundOrderID,
			Seq:              it.Seq,
			OutboundMethod:   method,
			Code:             it.Code,
			Name:             it.Name,
			Sku:              it.SKU,
			Barcode:          it.Barcode,
			Uom:              it.UOM,
			PackageHu:        it.PackageHU,
			ItemCount:        it.ItemCount,
			UnitValue:        it.UnitValue,
			TotalValue:       it.TotalValue,
			GrossWeight:      it.GrossWeight,
			Volume:           it.Volume,
			ProductionDate:   it.ProductionDate,
			ShelfLife:        it.ShelfLife,
			ExpiryDate:       it.ExpiryDate,
			ProductDimension: it.ProductDimension,
			ProductType:      it.ProductType,
			Measure:          it.Measure,
		})
		if err != nil {
			if database.IsUniqueViolation(err) {
				return nil, errs.NewDuplicateError("OUTBOUND_ORDER_ITEM_ALREADY_EXISTS", "outbound order item already exists", nil)
			}
			return nil, err
		}
		out = append(out, itemToDomain(*row))
	}
	return out, nil
}

func (r *outboundOrderRepo) ListOutboundOrderItemsByParent(ctx context.Context, orgID, outboundOrderID string) ([]domain.OutboundOrderItem, error) {
	db := r.getDB(ctx)
	rows, err := r.q.ListOutboundOrderItemsByParent(ctx, db, outbounddb.ListOutboundOrderItemsByParentParams{
		OrgID:           orgID,
		OutboundOrderID: outboundOrderID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.OutboundOrderItem, len(rows))
	for i, row := range rows {
		out[i] = itemToDomain(row)
	}
	return out, nil
}

func (r *outboundOrderRepo) RetryUpdateOutboundOrder(ctx context.Context, id, orgID string, mutateFn func(*domain.OutboundOrder) error) (*domain.OutboundOrder, error) {
	var result *domain.OutboundOrder
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		o, err := r.GetOutboundOrderByID(txCtx, id, orgID)
		if err != nil {
			return err
		}
		if err := mutateFn(o); err != nil {
			return err
		}

		tx := transaction.TxFromCtx(txCtx)
		updated, err := r.q.UpdateOutboundOrder(txCtx, tx, outbounddb.UpdateOutboundOrderParams{
			WmsStatus:   outbounddb.WmsStatusOutbound(o.WMSStatus),
			UpdatedByID: o.UpdatedByID,
			NewVersion:  o.Version + 1,
			ID:          o.ID,
			OrgID:       o.OrgID,
			Version:     o.Version,
		})
		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("OUTBOUND_ORDER_UPDATE_CONFLICT", "outbound order was updated by another transaction, please retry", nil)
			}
			return err
		}
		mapped := headerToDomain(*updated)
		result = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
