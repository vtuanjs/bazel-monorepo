package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CreateUnitLoads creates `input.Quantity` unit loads for the org,
// each receiving a sequential code via the counter service.
// All inserts happen within a single transaction.
func (c *Command) CreateUnitLoads(ctx context.Context, input domain.CreateUnitLoadsInput) ([]domain.UnitLoadOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	var results []domain.UnitLoadOutput

	err := transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		results = make([]domain.UnitLoadOutput, 0, input.Quantity)
		for i := int32(0); i < input.Quantity; i++ {
			code, err := c.counter.NextCode(txCtx, input.OrgID, "UL")
			if err != nil {
				return err
			}

			ul := domain.New(input.OrgID, code, actorID)
			saved, err := c.repo.InsertUnitLoad(txCtx, &ul)
			if err != nil {
				return err
			}
			results = append(results, *domain.ToOutput(saved))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

// UpdateUnitLoad updates the status and/or items of a unit load using
// optimistic concurrency control.
func (c *Command) UpdateUnitLoad(ctx context.Context, input domain.UpdateUnitLoadInput) (*domain.UnitLoadOutput, error) {
	result, err := c.repo.RetryUpdateUnitLoad(ctx, input.ID, func(ul *domain.UnitLoad) error {
		if err := ul.Update(input); err != nil {
			return err
		}
		ul.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

// DeleteUnitLoad soft-deletes a unit load by setting deleted_at.
func (c *Command) DeleteUnitLoad(ctx context.Context, input domain.DeleteUnitLoadInput) error {
	_, err := c.repo.RetryUpdateUnitLoad(ctx, input.ID, func(ul *domain.UnitLoad) error {
		if err := ul.SoftDelete(input.Version); err != nil {
			return err
		}
		ul.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}
