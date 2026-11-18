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

func (c *Command) UpdatePoint(ctx context.Context, in domain.UpdatePointInput) (*domain.PointOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	result, err := c.repo.RetryUpdatePoint(ctx, in.ID, in.OrgID, func(p *domain.Point) error {
		p.Update(in)
		p.MarkUpdated(actorID)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *Command) DeletePoint(ctx context.Context, in domain.DeletePointInput) error {
	actorID := cserver.UserIDFromCtx(ctx)
	_, err := c.repo.RetryUpdatePoint(ctx, in.ID, in.OrgID, func(p *domain.Point) error {
		p.SoftDelete()
		p.MarkUpdated(actorID)
		return nil
	})
	return err
}
