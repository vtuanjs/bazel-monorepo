package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/domain"
	transferdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/repository/db"
)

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
