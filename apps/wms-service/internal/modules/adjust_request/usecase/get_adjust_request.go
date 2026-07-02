package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/domain"
	adjustdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetAdjustRequest(ctx context.Context, id, orgID string) (*domain.AdjustRequestOutput, error) {
	db := q.getDB(ctx)

	row, err := q.q.GetAdjustRequestByID(ctx, db, adjustdb.GetAdjustRequestByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ADJUST_REQUEST_NOT_FOUND", "adjust request not found", nil)
	}

	itemRows, err := q.q.ListAdjustRequestItemsByParent(ctx, db, adjustdb.ListAdjustRequestItemsByParentParams{
		OrgID:           orgID,
		AdjustRequestID: id,
	})
	if err != nil {
		return nil, err
	}

	return headerRowToOutput(*row, itemRows), nil
}
