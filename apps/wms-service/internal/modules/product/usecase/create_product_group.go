package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) CreateProductGroup(ctx context.Context, in domain.CreateProductGroupInput) (*domain.ProductGroupOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	code, err := c.counter.NextCode(ctx, in.OrgID, "PG")
	if err != nil {
		return nil, err
	}
	pg := domain.NewProductGroup(in.OrgID, in.Name, code, in.Remark, actorID)
	saved, err := c.pgRepo.InsertProductGroup(ctx, &pg)
	if err != nil {
		return nil, err
	}
	return domain.ToProductGroupOutput(saved), nil
}
