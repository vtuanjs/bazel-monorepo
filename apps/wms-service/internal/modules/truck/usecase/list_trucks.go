package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	truckdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/repository/db"
)

func (q *query) ListTrucks(ctx context.Context, in domain.ListTrucksInput) ([]domain.TruckOutput, int32, error) {
	db := q.getDB(ctx)

	f := toDBFilter(in.Filter)
	search := optionalStr(in.Search)

	total, err := q.q.CountTrucks(ctx, db, truckdb.CountTrucksParams{
		OrgID:                  in.OrgID,
		TruckType:              f.truckType,
		TruckTypes:             f.truckTypes,
		TrailerType:            f.trailerType,
		Status:                 f.status,
		IgnoreIds:              f.ignoreIDs,
		CapacityMin:            in.Filter.CapacityMin,
		CapacityMax:            in.Filter.CapacityMax,
		CbmMin:                 in.Filter.CBMMin,
		CbmMax:                 in.Filter.CBMMax,
		RegistrationExpiryFrom: in.Filter.RegistrationExpiryFrom,
		RegistrationExpiryTo:   in.Filter.RegistrationExpiryTo,
		InsuranceExpiryFrom:    in.Filter.InsuranceExpiryFrom,
		InsuranceExpiryTo:      in.Filter.InsuranceExpiryTo,
		BankExpiryFrom:         in.Filter.BankExpiryFrom,
		BankExpiryTo:           in.Filter.BankExpiryTo,
		CreatedFrom:            in.Filter.CreatedFrom,
		CreatedTo:              in.Filter.CreatedTo,
		Search:                 search,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListTrucks(ctx, db, truckdb.ListTrucksParams{
		OrgID:                  in.OrgID,
		TruckType:              f.truckType,
		TruckTypes:             f.truckTypes,
		TrailerType:            f.trailerType,
		Status:                 f.status,
		IgnoreIds:              f.ignoreIDs,
		CapacityMin:            in.Filter.CapacityMin,
		CapacityMax:            in.Filter.CapacityMax,
		CbmMin:                 in.Filter.CBMMin,
		CbmMax:                 in.Filter.CBMMax,
		RegistrationExpiryFrom: in.Filter.RegistrationExpiryFrom,
		RegistrationExpiryTo:   in.Filter.RegistrationExpiryTo,
		InsuranceExpiryFrom:    in.Filter.InsuranceExpiryFrom,
		InsuranceExpiryTo:      in.Filter.InsuranceExpiryTo,
		BankExpiryFrom:         in.Filter.BankExpiryFrom,
		BankExpiryTo:           in.Filter.BankExpiryTo,
		CreatedFrom:            in.Filter.CreatedFrom,
		CreatedTo:              in.Filter.CreatedTo,
		Search:                 search,
		Lmt:                    in.Limit,
		Off:                    in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.TruckOutput, len(rows))
	for i, row := range rows {
		out[i] = rowToOutput(row)
	}
	return out, int32(total), nil
}
