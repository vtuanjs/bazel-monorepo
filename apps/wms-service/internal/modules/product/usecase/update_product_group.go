package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) UpdateProductGroup(ctx context.Context, in domain.UpdateProductGroupInput) (*domain.ProductGroupOutput, error) {
	result, err := c.pgRepo.RetryUpdateProductGroup(ctx, in.ID, in.OrgID, func(pg *domain.ProductGroup) error {
		pg.Name = in.Name
		if in.Remark != "" {
			pg.Remark = &in.Remark
		} else {
			pg.Remark = nil
		}
		pg.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToProductGroupOutput(result), nil
}
