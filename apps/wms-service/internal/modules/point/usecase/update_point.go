package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) UpdatePoint(ctx context.Context, in domain.UpdatePointInput) (*domain.PointOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	result, err := c.repo.RetryUpdatePoint(ctx, in.ID, in.OrgID, func(p *domain.Point) error {
		p.Name = in.Name
		p.Latitude = in.Latitude
		p.Longitude = in.Longitude
		p.Address = in.Address
		p.Remark = in.Remark
		p.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}
