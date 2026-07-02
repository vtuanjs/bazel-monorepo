package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	inbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type inboundOrderRepo struct {
	db database.Pool
	q  inbounddb.Querier
}

// NewPostgres builds the Postgres-backed InboundOrderRepository.
func NewPostgres(db database.Pool) domain.InboundOrderRepository {
	return &inboundOrderRepo{db: db, q: inbounddb.New()}
}

func (r *inboundOrderRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func headerToDomain(row inbounddb.InboundOrder) domain.InboundOrder {
	var qc *domain.EQualityControl
	if row.QcStatus != nil {
		q := domain.EQualityControl(*row.QcStatus)
		qc = &q
	}
	return domain.InboundOrder{
		ID:                     row.ID,
		OrgID:                  row.OrgID,
		CreatedAt:              row.CreatedAt,
		UpdatedAt:              row.UpdatedAt,
		CreatedByID:            row.CreatedByID,
		UpdatedByID:            row.UpdatedByID,
		DeletedAt:              row.DeletedAt,
		Version:                row.Version,
		Code:                   row.Code,
		WarehouseCode:          row.WarehouseCode,
		Warehouse:              row.Warehouse,
		Transporter:            row.Transporter,
		Transportation:         row.Transportation,
		General:                row.General,
		TotalCount:             row.TotalCount,
		TotalGrossWeight:       row.TotalGrossWeight,
		TotalVolume:            row.TotalVolume,
		TotalValue:             row.TotalValue,
		Remark:                 row.Remark,
		WMSStatus:              domain.EInboundStatus(row.WmsStatus),
		QCStatus:               qc,
		Source:                 domain.EOrderSource(row.Source),
		RefOMS:                 row.RefOms,
		AllowCreateReceiptNote: row.AllowCreateReceiptNote,
	}
}

func itemToDomain(row inbounddb.InboundOrderItem) domain.InboundOrderItem {
	return domain.InboundOrderItem{
		ID:               row.ID,
		OrgID:            row.OrgID,
		InboundOrderID:   row.InboundOrderID,
		Seq:              row.Seq,
		BatchNo:          row.BatchNo,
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

func (r *inboundOrderRepo) GetInboundOrderByID(ctx context.Context, id, orgID string) (*domain.InboundOrder, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetInboundOrderByID(ctx, db, inbounddb.GetInboundOrderByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("INBOUND_ORDER_NOT_FOUND", "inbound order not found", nil)
	}
	result := headerToDomain(*row)
	return &result, nil
}

func (r *inboundOrderRepo) InsertInboundOrder(ctx context.Context, o *domain.InboundOrder) (*domain.InboundOrder, error) {
	db := r.getDB(ctx)
	row, err := r.q.InsertInboundOrder(ctx, db, inbounddb.InsertInboundOrderParams{
		ID:                     o.ID,
		OrgID:                  o.OrgID,
		Code:                   o.Code,
		WarehouseCode:          o.WarehouseCode,
		Warehouse:              o.Warehouse,
		Transporter:            o.Transporter,
		Transportation:         o.Transportation,
		General:                o.General,
		TotalCount:             o.TotalCount,
		TotalGrossWeight:       o.TotalGrossWeight,
		TotalVolume:            o.TotalVolume,
		TotalValue:             o.TotalValue,
		Remark:                 o.Remark,
		WmsStatus:              inbounddb.WmsStatusInbound(o.WMSStatus),
		Source:                 inbounddb.OrderSource(o.Source),
		RefOms:                 o.RefOMS,
		AllowCreateReceiptNote: o.AllowCreateReceiptNote,
		CreatedByID:            o.CreatedByID,
		UpdatedByID:            o.UpdatedByID,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("INBOUND_ORDER_ALREADY_EXISTS", "inbound order already exists in this org", nil)
		}
		return nil, err
	}
	result := headerToDomain(*row)
	return &result, nil
}

func (r *inboundOrderRepo) InsertInboundOrderItems(ctx context.Context, items []domain.InboundOrderItem) ([]domain.InboundOrderItem, error) {
	db := r.getDB(ctx)
	out := make([]domain.InboundOrderItem, 0, len(items))
	for i := range items {
		it := items[i]
		row, err := r.q.InsertInboundOrderItem(ctx, db, inbounddb.InsertInboundOrderItemParams{
			ID:               it.ID,
			OrgID:            it.OrgID,
			InboundOrderID:   it.InboundOrderID,
			Seq:              it.Seq,
			BatchNo:          it.BatchNo,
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
				return nil, errs.NewDuplicateError("INBOUND_ORDER_ITEM_ALREADY_EXISTS", "inbound order item already exists", nil)
			}
			return nil, err
		}
		out = append(out, itemToDomain(*row))
	}
	return out, nil
}

func (r *inboundOrderRepo) ListInboundOrderItemsByParent(ctx context.Context, orgID, inboundOrderID string) ([]domain.InboundOrderItem, error) {
	db := r.getDB(ctx)
	rows, err := r.q.ListInboundOrderItemsByParent(ctx, db, inbounddb.ListInboundOrderItemsByParentParams{
		OrgID:          orgID,
		InboundOrderID: inboundOrderID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.InboundOrderItem, len(rows))
	for i, row := range rows {
		out[i] = itemToDomain(row)
	}
	return out, nil
}

func (r *inboundOrderRepo) RetryUpdateInboundOrder(ctx context.Context, id, orgID string, mutateFn func(*domain.InboundOrder) error) (*domain.InboundOrder, error) {
	var result *domain.InboundOrder
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		o, err := r.GetInboundOrderByID(txCtx, id, orgID)
		if err != nil {
			return err
		}
		if err := mutateFn(o); err != nil {
			return err
		}

		tx := transaction.TxFromCtx(txCtx)
		var qc *inbounddb.QualityControl
		if o.QCStatus != nil {
			v := inbounddb.QualityControl(*o.QCStatus)
			qc = &v
		}
		updated, err := r.q.UpdateInboundOrder(txCtx, tx, inbounddb.UpdateInboundOrderParams{
			WmsStatus:   inbounddb.WmsStatusInbound(o.WMSStatus),
			QcStatus:    qc,
			UpdatedByID: o.UpdatedByID,
			NewVersion:  o.Version + 1,
			ID:          o.ID,
			OrgID:       o.OrgID,
			Version:     o.Version,
		})
		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("INBOUND_ORDER_UPDATE_CONFLICT", "inbound order was updated by another transaction, please retry", nil)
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
