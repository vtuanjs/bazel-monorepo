package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	productdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetProductGroup(ctx context.Context, id, orgID string) (*domain.ProductGroupOutput, error) {
	row, err := q.q.GetProductGroupByID(ctx, q.getDB(ctx), productdb.GetProductGroupByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("PRODUCT_GROUP_NOT_FOUND", "product group not found", nil)
	}
	return pgRowToOutput(*row), nil
}
