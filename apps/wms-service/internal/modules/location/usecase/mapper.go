package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/domain"
	locationdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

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
