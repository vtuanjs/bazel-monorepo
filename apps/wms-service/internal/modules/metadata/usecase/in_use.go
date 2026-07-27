package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
)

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
