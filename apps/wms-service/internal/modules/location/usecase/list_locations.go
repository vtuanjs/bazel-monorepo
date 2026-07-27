package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/domain"
	locationdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/repository/db"
)

func (q *query) ListProvinces(ctx context.Context) ([]domain.ProvinceOutput, error) {
	rows, err := q.q.ListProvinces(ctx, q.getDB(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]domain.ProvinceOutput, len(rows))
	for i, row := range rows {
		out[i] = provinceRowToOutput(row)
	}
	return out, nil
}

func (q *query) ListDistricts(ctx context.Context, provinceID string) ([]domain.DistrictOutput, error) {
	rows, err := q.q.ListDistrictsByProvince(ctx, q.getDB(ctx), locationdb.ListDistrictsByProvinceParams{
		ProvinceID: provinceID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.DistrictOutput, len(rows))
	for i, row := range rows {
		out[i] = districtRowToOutput(row)
	}
	return out, nil
}

func (q *query) ListWards(ctx context.Context, districtID string) ([]domain.WardOutput, error) {
	rows, err := q.q.ListWardsByDistrict(ctx, q.getDB(ctx), locationdb.ListWardsByDistrictParams{
		DistrictID: districtID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.WardOutput, len(rows))
	for i, row := range rows {
		out[i] = wardRowToOutput(row)
	}
	return out, nil
}
