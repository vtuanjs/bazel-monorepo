package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/domain"
	locationdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (q *Query) ListProvinces(ctx context.Context) ([]domain.ProvinceOutput, error) {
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

func (q *Query) ListDistricts(ctx context.Context, provinceID string) ([]domain.DistrictOutput, error) {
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

func (q *Query) ListWards(ctx context.Context, districtID string) ([]domain.WardOutput, error) {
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

func provinceRowToOutput(row locationdb.Province) domain.ProvinceOutput {
	return domain.ProvinceOutput{
		ID:                 row.ID,
		Name:               row.Name,
		NameWithType:       val.DerefStr(row.NameWithType),
		Type:               val.DerefStr(row.Type),
		Slug:               val.DerefStr(row.Slug),
		Lat:                derefFloat(row.Lat),
		Long:               derefFloat(row.Long),
		ThirdPartyLogistic: derefBytes(row.ThirdPartyLogistic),
	}
}

func districtRowToOutput(row locationdb.District) domain.DistrictOutput {
	return domain.DistrictOutput{
		ID:                 row.ID,
		ParentCode:         row.ParentCode,
		Name:               row.Name,
		NameWithType:       val.DerefStr(row.NameWithType),
		Type:               val.DerefStr(row.Type),
		Slug:               val.DerefStr(row.Slug),
		Path:               val.DerefStr(row.Path),
		PathWithType:       val.DerefStr(row.PathWithType),
		Latitude:           derefFloat(row.Latitude),
		Longitude:          derefFloat(row.Longitude),
		ThirdPartyLogistic: derefBytes(row.ThirdPartyLogistic),
	}
}

func wardRowToOutput(row locationdb.Ward) domain.WardOutput {
	return domain.WardOutput{
		ID:                 row.ID,
		ParentCode:         row.ParentCode,
		Name:               val.DerefStr(row.Name),
		NameWithType:       val.DerefStr(row.NameWithType),
		Type:               val.DerefStr(row.Type),
		Slug:               val.DerefStr(row.Slug),
		Path:               val.DerefStr(row.Path),
		PathWithType:       val.DerefStr(row.PathWithType),
		Latitude:           derefFloat(row.Latitude),
		Longitude:          derefFloat(row.Longitude),
		ThirdPartyLogistic: derefBytes(row.ThirdPartyLogistic),
	}
}

func derefFloat(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}

func derefBytes(b *[]byte) []byte {
	if b == nil {
		return nil
	}
	return *b
}
