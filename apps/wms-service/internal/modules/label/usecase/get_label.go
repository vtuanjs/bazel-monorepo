package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/domain"
	labeldb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetLabel(ctx context.Context, id, orgID string) (*domain.LabelOutput, error) {
	row, err := q.q.GetLabelByID(ctx, q.getDB(ctx), labeldb.GetLabelByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("LABEL_NOT_FOUND", "label not found", nil)
	}
	return rowToOutput(*row), nil
}
