package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) CreatePoint(ctx context.Context, in domain.CreatePointInput) (*domain.PointOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	code, err := c.counter.NextCode(ctx, in.OrgID, "PT")
	if err != nil {
		return nil, err
	}
	p := domain.NewPoint(in.OrgID, in.Name, code, in.Latitude, in.Longitude, in.Address, in.Remark, actorID)
	saved, err := c.repo.InsertPoint(ctx, &p)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}
