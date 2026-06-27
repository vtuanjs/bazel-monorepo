package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/domain"
	checkdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *Query) GetChecking(ctx context.Context, id, orgID string) (*domain.CheckingOutput, error) {
	row, err := q.q.GetCheckingByID(ctx, q.getDB(ctx), checkdb.GetCheckingByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("CHECKING_NOT_FOUND", "checking not found", nil)
	}
	return rowToOutput(*row), nil
}
