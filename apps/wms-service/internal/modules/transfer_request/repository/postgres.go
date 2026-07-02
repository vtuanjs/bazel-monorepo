package repository

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/domain"
	transferdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

type transferRequestRepo struct {
	db database.Pool
	q  transferdb.Querier
}

// NewPostgres builds the Postgres-backed TransferRequestRepository.
func NewPostgres(db database.Pool) domain.TransferRequestRepository {
	return &transferRequestRepo{db: db, q: transferdb.New()}
}

func (r *transferRequestRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func headerToDomain(row transferdb.TransferRequest) domain.TransferRequest {
	return domain.TransferRequest{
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

func derefBytes(b *[]byte) []byte {
	if b == nil {
		return nil
	}
	return *b
}

func itemToDomain(row transferdb.TransferRequestItem) domain.TransferRequestItem {
	return domain.TransferRequestItem{
		ID:                row.ID,
		OrgID:             row.OrgID,
		TransferRequestID: row.TransferRequestID,
		Seq:               row.Seq,
		ItemCode:          row.ItemCode,
		Name:              row.Name,
		SKU:               row.Sku,
		UOM:               derefBytes(row.Uom),
		PackageHU:         derefBytes(row.PackageHu),
		Quantity:          row.Quantity,
		FromLocation:      derefBytes(row.FromLocation),
		ToLocation:        derefBytes(row.ToLocation),
		InventoryID:       val.DerefStr(row.InventoryID),
		Data:              stringFromBytes(row.Data),
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
		CreatedByID:       row.CreatedByID,
		UpdatedByID:       row.UpdatedByID,
		DeletedAt:         row.DeletedAt,
		Version:           row.Version,
	}
}

func stringFromBytes(b *[]byte) *string {
	if b == nil {
		return nil
	}
	s := string(*b)
	return &s
}

func (r *transferRequestRepo) GetTransferRequestByID(ctx context.Context, id, orgID string) (*domain.TransferRequest, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetTransferRequestByID(ctx, db, transferdb.GetTransferRequestByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("TRANSFER_REQUEST_NOT_FOUND", "transfer request not found", nil)
	}
	result := headerToDomain(*row)
	return &result, nil
}

func (r *transferRequestRepo) InsertTransferRequest(ctx context.Context, tr *domain.TransferRequest) (*domain.TransferRequest, error) {
	db := r.getDB(ctx)
	row, err := r.q.InsertTransferRequest(ctx, db, transferdb.InsertTransferRequestParams{
		ID:          tr.ID,
		OrgID:       tr.OrgID,
		Code:        tr.Code,
		Remark:      tr.Remark,
		CreatedByID: tr.CreatedByID,
		UpdatedByID: tr.UpdatedByID,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("TRANSFER_REQUEST_ALREADY_EXISTS", "transfer request already exists in this org", nil)
		}
		return nil, err
	}
	result := headerToDomain(*row)
	return &result, nil
}

func bytesPtr(b []byte) *[]byte {
	if b == nil {
		return nil
	}
	return &b
}

func bytesFromString(s *string) *[]byte {
	if s == nil {
		return nil
	}
	b := []byte(*s)
	return &b
}

func (r *transferRequestRepo) InsertTransferRequestItems(ctx context.Context, items []domain.TransferRequestItem) ([]domain.TransferRequestItem, error) {
	db := r.getDB(ctx)
	out := make([]domain.TransferRequestItem, 0, len(items))
	for i := range items {
		it := items[i]
		row, err := r.q.InsertTransferRequestItem(ctx, db, transferdb.InsertTransferRequestItemParams{
			ID:                it.ID,
			OrgID:             it.OrgID,
			TransferRequestID: it.TransferRequestID,
			Seq:               it.Seq,
			ItemCode:          it.ItemCode,
			Name:              it.Name,
			Sku:               it.SKU,
			Uom:               bytesPtr(it.UOM),
			PackageHu:         bytesPtr(it.PackageHU),
			Quantity:          it.Quantity,
			FromLocation:      bytesPtr(it.FromLocation),
			ToLocation:        bytesPtr(it.ToLocation),
			InventoryID:       val.PtrStr(it.InventoryID),
			Data:              bytesFromString(it.Data),
			CreatedByID:       it.CreatedByID,
			UpdatedByID:       it.UpdatedByID,
		})
		if err != nil {
			if database.IsUniqueViolation(err) {
				return nil, errs.NewDuplicateError("TRANSFER_REQUEST_ITEM_ALREADY_EXISTS", "transfer request item already exists", nil)
			}
			return nil, err
		}
		out = append(out, itemToDomain(*row))
	}
	return out, nil
}

func (r *transferRequestRepo) ListTransferRequestItemsByParent(ctx context.Context, orgID, transferRequestID string) ([]domain.TransferRequestItem, error) {
	db := r.getDB(ctx)
	rows, err := r.q.ListTransferRequestItemsByParent(ctx, db, transferdb.ListTransferRequestItemsByParentParams{
		OrgID:             orgID,
		TransferRequestID: transferRequestID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.TransferRequestItem, len(rows))
	for i, row := range rows {
		out[i] = itemToDomain(row)
	}
	return out, nil
}
