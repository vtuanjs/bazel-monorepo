package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/domain"
	transferdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (q *query) GetTransferRequest(ctx context.Context, id, orgID string) (*domain.TransferRequestOutput, error) {
	db := q.getDB(ctx)

	row, err := q.q.GetTransferRequestByID(ctx, db, transferdb.GetTransferRequestByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("TRANSFER_REQUEST_NOT_FOUND", "transfer request not found", nil)
	}

	itemRows, err := q.q.ListTransferRequestItemsByParent(ctx, db, transferdb.ListTransferRequestItemsByParentParams{
		OrgID:             orgID,
		TransferRequestID: id,
	})
	if err != nil {
		return nil, err
	}

	return headerRowToOutput(*row, itemRows), nil
}

func (q *query) ListTransferRequests(ctx context.Context, in domain.ListTransferRequestsInput) ([]domain.TransferRequestOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountTransferRequests(ctx, db, transferdb.CountTransferRequestsParams{OrgID: in.OrgID})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListTransferRequests(ctx, db, transferdb.ListTransferRequestsParams{
		OrgID: in.OrgID,
		Lmt:   in.Limit,
		Off:   in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.TransferRequestOutput, len(rows))
	for i, row := range rows {
		itemRows, err := q.q.ListTransferRequestItemsByParent(ctx, db, transferdb.ListTransferRequestItemsByParentParams{
			OrgID:             in.OrgID,
			TransferRequestID: row.ID,
		})
		if err != nil {
			return nil, 0, err
		}
		out[i] = *headerRowToOutput(row, itemRows)
	}
	return out, int32(total), nil
}

func headerRowToOutput(row transferdb.TransferRequest, itemRows []transferdb.TransferRequestItem) *domain.TransferRequestOutput {
	items := make([]domain.TransferRequestItemOutput, len(itemRows))
	for i, ir := range itemRows {
		items[i] = itemRowToOutput(ir)
	}
	return &domain.TransferRequestOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Code:      val.DerefStr(row.Code),
		Remark:    val.DerefStr(row.Remark),
		Items:     items,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func itemRowToOutput(row transferdb.TransferRequestItem) domain.TransferRequestItemOutput {
	var qty float64
	if row.Quantity != nil {
		qty = row.Quantity.InexactFloat64()
	}
	var data string
	if row.Data != nil {
		data = string(*row.Data)
	}
	return domain.TransferRequestItemOutput{
		ID:                row.ID,
		OrgID:             row.OrgID,
		TransferRequestID: row.TransferRequestID,
		Seq:               row.Seq,
		ItemCode:          val.DerefStr(row.ItemCode),
		Name:              val.DerefStr(row.Name),
		SKU:               val.DerefStr(row.Sku),
		UOM:               derefBytes(row.Uom),
		PackageHU:         derefBytes(row.PackageHu),
		Quantity:          qty,
		FromLocation:      derefBytes(row.FromLocation),
		ToLocation:        derefBytes(row.ToLocation),
		InventoryID:       val.DerefStr(row.InventoryID),
		Data:              data,
	}
}

func derefBytes(b *[]byte) []byte {
	if b == nil {
		return nil
	}
	return *b
}
