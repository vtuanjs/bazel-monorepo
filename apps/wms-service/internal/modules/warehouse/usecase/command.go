package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) CreateWarehouseZone(ctx context.Context, in domain.CreateWarehouseZoneInput) (*domain.WarehouseZoneOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	code, err := c.counter.NextCode(ctx, in.OrgID, "WZ")
	if err != nil {
		return nil, err
	}
	var remarkPtr *string
	if in.Remark != "" {
		r := in.Remark
		remarkPtr = &r
	}
	wz := domain.NewWarehouseZone(in.OrgID, in.Name, code, remarkPtr, in.TotalRows, in.TotalColumns, in.TotalLevels, actorID)
	saved, err := c.zoneRepo.InsertWarehouseZone(ctx, &wz)
	if err != nil {
		return nil, err
	}
	return domain.ToZoneOutput(saved), nil
}

func (c *Command) UpdateWarehouseZone(ctx context.Context, in domain.UpdateWarehouseZoneInput) (*domain.WarehouseZoneOutput, error) {
	result, err := c.zoneRepo.RetryUpdateWarehouseZone(ctx, in.ID, in.OrgID, func(wz *domain.WarehouseZone) error {
		wz.Update(in)
		wz.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToZoneOutput(result), nil
}

func (c *Command) DeleteWarehouseZone(ctx context.Context, in domain.DeleteWarehouseZoneInput) error {
	_, err := c.zoneRepo.RetryUpdateWarehouseZone(ctx, in.ID, in.OrgID, func(wz *domain.WarehouseZone) error {
		wz.SoftDelete()
		wz.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}

func (c *Command) CreateWarehouseLocation(ctx context.Context, in domain.CreateWarehouseLocationInput) (*domain.WarehouseLocationOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	code, err := c.counter.NextCode(ctx, in.OrgID, "WL")
	if err != nil {
		return nil, err
	}
	var remarkPtr *string
	if in.Remark != "" {
		r := in.Remark
		remarkPtr = &r
	}
	wl := domain.NewWarehouseLocation(in.OrgID, in.WarehouseZoneID, in.Name, code, in.RowNo, in.ColumnNo, in.LevelNo, remarkPtr, actorID)
	saved, err := c.locRepo.InsertWarehouseLocation(ctx, &wl)
	if err != nil {
		return nil, err
	}
	return domain.ToLocationOutput(saved), nil
}

func (c *Command) UpdateWarehouseLocation(ctx context.Context, in domain.UpdateWarehouseLocationInput) (*domain.WarehouseLocationOutput, error) {
	result, err := c.locRepo.RetryUpdateWarehouseLocation(ctx, in.ID, in.OrgID, func(wl *domain.WarehouseLocation) error {
		wl.Update(in)
		wl.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToLocationOutput(result), nil
}

func (c *Command) DeleteWarehouseLocation(ctx context.Context, in domain.DeleteWarehouseLocationInput) error {
	_, err := c.locRepo.RetryUpdateWarehouseLocation(ctx, in.ID, in.OrgID, func(wl *domain.WarehouseLocation) error {
		wl.SoftDelete()
		wl.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}
