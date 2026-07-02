package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/domain"
	transferdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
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
