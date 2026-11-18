package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
)

func (c *Command) CreateMetadata(ctx context.Context, in domain.CreateMetadataInput) (*domain.MetadataOutput, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}

	actorID := cserver.UserIDFromCtx(ctx)

	// The counter is keyed by type, so each type carries its own sequence.
	count, err := c.counter.NextCount(ctx, in.OrgID, string(in.Type))
	if err != nil {
		return nil, err
	}

	m := domain.NewMetadata(in.OrgID, in, count, actorID)
	saved, err := c.repo.InsertMetadata(ctx, &m)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}

func (c *Command) UpdateMetadata(ctx context.Context, in domain.UpdateMetadataInput) (*domain.MetadataOutput, error) {
	result, err := c.repo.RetryUpdateMetadata(ctx, in.ID, in.OrgID, func(m *domain.Metadata) error {
		if err := m.Update(in, c.inUseCheck(ctx, m)); err != nil {
			return err
		}
		m.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *Command) DeleteMetadata(ctx context.Context, in domain.DeleteMetadataInput) error {
	_, err := c.repo.RetryUpdateMetadata(ctx, in.ID, in.OrgID, func(m *domain.Metadata) error {
		if err := m.SoftDelete(c.inUseCheck(ctx, m)); err != nil {
			return err
		}
		m.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}

// metadataInUse reports whether any entity references this reference-data
// entry. Legacy sent PRODUCT_CHECK_METADATA over the broker; in the unified
// service it is a local query (06-oms-tms-merge-plan.md §1).
//
// Only ProductUOM is checkable today because `products.uom` is the sole
// metadata reference the products table carries. Legacy also mapped
// ProductType and WarehouseType; those come back when product is widened to
// the OMS master (plan §3.1). Types with no mapping are never in use — note
// the legacy code fell through to an unfiltered findOne here and reported
// "used" whenever the org had any product at all; that behaviour is a bug and
// is not reproduced.
func metadataInUse(ctx context.Context, q metadatadb.Querier, db database.DB, m *domain.Metadata) (bool, error) {
	if m.Type != domain.TypeProductUOM {
		return false, nil
	}
	en := m.En
	count, err := q.CountProductsUsingUom(ctx, db, metadatadb.CountProductsUsingUomParams{
		OrgID: m.OrgID,
		Uom:   &en,
	})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// inUseCheck binds metadataInUse to m for the domain's lazy in-use rule.
func (c *Command) inUseCheck(ctx context.Context, m *domain.Metadata) domain.InUseFunc {
	return func() (bool, error) {
		return metadataInUse(ctx, c.q, c.getDB(ctx), m)
	}
}
