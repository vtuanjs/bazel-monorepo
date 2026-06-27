package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/domain"
	uldb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// GetByID fetches a single unit load by its ID for the read path.
// It queries the DB directly (no repository interface) per the read-path convention.
func (q *Query) GetByID(ctx context.Context, id string) (*domain.UnitLoadOutput, error) {
	db := q.getDB(ctx)
	row, err := q.q.GetUnitLoadByID(ctx, db, uldb.GetUnitLoadByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("UNIT_LOAD_NOT_FOUND", "unit load not found", nil)
	}
	return getByIDRowToOutput(*row), nil
}
