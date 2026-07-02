package repository

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/domain"
	adjustdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type adjustRequestRepo struct {
	db database.Pool
	q  adjustdb.Querier
}

// NewPostgres builds the Postgres-backed AdjustRequestRepository.
func NewPostgres(db database.Pool) domain.AdjustRequestRepository {
	return &adjustRequestRepo{db: db, q: adjustdb.New()}
}

func (r *adjustRequestRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func headerToDomain(row adjustdb.AdjustRequest) domain.AdjustRequest {
	return domain.AdjustRequest{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Code:        row.Code,
		Remark:      row.Remark,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		DeletedAt:   row.DeletedAt,
		Version:     row.Version,
	}
}

func itemToDomain(row adjustdb.AdjustRequestItem) domain.AdjustRequestItem {
	return domain.AdjustRequestItem{
		ID:               row.ID,
		OrgID:            row.OrgID,
		AdjustRequestID:  row.AdjustRequestID,
		Seq:              row.Seq,
		Code:             row.Code,
		Name:             row.Name,
		SKU:              row.Sku,
		PackageHU:        row.PackageHu,
		Location:         row.Location,
		SystemQuantity:   row.SystemQuantity,
		CBM:              row.Cbm,
		AdjustType:       domain.EAdjustType(row.AdjustType),
		AdjustQuantity:   row.AdjustQuantity,
		FinalQuantity:    row.FinalQuantity,
		Reason:           domain.EAdjustReason(row.Reason),
		Remark:           row.Remark,
		AdjustExpiryDate: row.AdjustExpiryDate,
		InventoryID:      row.InventoryID,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
		CreatedByID:      row.CreatedByID,
		UpdatedByID:      row.UpdatedByID,
		DeletedAt:        row.DeletedAt,
		Version:          row.Version,
	}
}

func (r *adjustRequestRepo) GetAdjustRequestByID(ctx context.Context, id, orgID string) (*domain.AdjustRequest, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetAdjustRequestByID(ctx, db, adjustdb.GetAdjustRequestByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ADJUST_REQUEST_NOT_FOUND", "adjust request not found", nil)
	}
	result := headerToDomain(*row)
	return &result, nil
}

func (r *adjustRequestRepo) InsertAdjustRequest(ctx context.Context, ar *domain.AdjustRequest) (*domain.AdjustRequest, error) {
	db := r.getDB(ctx)
	row, err := r.q.InsertAdjustRequest(ctx, db, adjustdb.InsertAdjustRequestParams{
		ID:          ar.ID,
		OrgID:       ar.OrgID,
		Code:        ar.Code,
		Remark:      ar.Remark,
		CreatedByID: ar.CreatedByID,
		UpdatedByID: ar.UpdatedByID,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("ADJUST_REQUEST_ALREADY_EXISTS", "adjust request already exists in this org", nil)
		}
		return nil, err
	}
	result := headerToDomain(*row)
	return &result, nil
}

func (r *adjustRequestRepo) InsertAdjustRequestItems(ctx context.Context, items []domain.AdjustRequestItem) ([]domain.AdjustRequestItem, error) {
	db := r.getDB(ctx)
	out := make([]domain.AdjustRequestItem, 0, len(items))
	for i := range items {
		it := items[i]
		row, err := r.q.InsertAdjustRequestItem(ctx, db, adjustdb.InsertAdjustRequestItemParams{
			ID:               it.ID,
			OrgID:            it.OrgID,
			AdjustRequestID:  it.AdjustRequestID,
			Seq:              it.Seq,
			Code:             it.Code,
			Name:             it.Name,
			Sku:              it.SKU,
			PackageHu:        it.PackageHU,
			Location:         it.Location,
			SystemQuantity:   it.SystemQuantity,
			Cbm:              it.CBM,
			AdjustType:       adjustdb.InventoryTransType(it.AdjustType),
			AdjustQuantity:   it.AdjustQuantity,
			FinalQuantity:    it.FinalQuantity,
			Reason:           adjustdb.AdjustReason(it.Reason),
			Remark:           it.Remark,
			AdjustExpiryDate: it.AdjustExpiryDate,
			InventoryID:      it.InventoryID,
			CreatedByID:      it.CreatedByID,
			UpdatedByID:      it.UpdatedByID,
		})
		if err != nil {
			if database.IsUniqueViolation(err) {
				return nil, errs.NewDuplicateError("ADJUST_REQUEST_ITEM_ALREADY_EXISTS", "adjust request item already exists", nil)
			}
			return nil, err
		}
		out = append(out, itemToDomain(*row))
	}
	return out, nil
}

func (r *adjustRequestRepo) ListAdjustRequestItemsByParent(ctx context.Context, orgID, adjustRequestID string) ([]domain.AdjustRequestItem, error) {
	db := r.getDB(ctx)
	rows, err := r.q.ListAdjustRequestItemsByParent(ctx, db, adjustdb.ListAdjustRequestItemsByParentParams{
		OrgID:           orgID,
		AdjustRequestID: adjustRequestID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.AdjustRequestItem, len(rows))
	for i, row := range rows {
		out[i] = itemToDomain(row)
	}
	return out, nil
}
