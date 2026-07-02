package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	invdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/repository/db"
)

// RecommendPickup returns FEFO-ordered pick locations for an item: each location
// holding on-hand stock, with its zone, earliest-expiry first.
func (q *Query) RecommendPickup(ctx context.Context, in domain.RecommendPickupInput) ([]domain.RecommendPickupOutput, error) {
	db := q.getDB(ctx)

	params := invdb.RecommendPickupLocationsParams{
		OrgID:       in.OrgID,
		ItemCode:    in.ItemCode,
		PackageHuID: in.PackageHUID,
	}
	if in.LocationCode != nil && *in.LocationCode != "" {
		params.LocationCode = in.LocationCode
	}

	rows, err := q.q.RecommendPickupLocations(ctx, db, params)
	if err != nil {
		return nil, err
	}
	out := make([]domain.RecommendPickupOutput, len(rows))
	for i, row := range rows {
		out[i] = pickupRowToOutput(row)
	}
	return out, nil
}

// RecommendPutawayByZone lists the locations of a zone with their current on-hand
// for an item, most-available first (candidate put-away slots).
func (q *Query) RecommendPutawayByZone(ctx context.Context, in domain.RecommendByZoneInput) ([]domain.RecommendZoneLocationOutput, error) {
	return q.recommendByZone(ctx, in)
}

// RecommendPicklistByZone lists the locations of a zone with their current on-hand
// for an item, most-available first (candidate pick slots).
func (q *Query) RecommendPicklistByZone(ctx context.Context, in domain.RecommendByZoneInput) ([]domain.RecommendZoneLocationOutput, error) {
	return q.recommendByZone(ctx, in)
}

func (q *Query) recommendByZone(ctx context.Context, in domain.RecommendByZoneInput) ([]domain.RecommendZoneLocationOutput, error) {
	db := q.getDB(ctx)
	rows, err := q.q.RecommendZoneLocations(ctx, db, invdb.RecommendZoneLocationsParams{
		OrgID:       in.OrgID,
		ZoneID:      in.ZoneID,
		ItemCode:    in.ItemCode,
		PackageHuID: in.PackageHUID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.RecommendZoneLocationOutput, len(rows))
	for i, row := range rows {
		out[i] = zoneRowToOutput(row)
	}
	return out, nil
}
