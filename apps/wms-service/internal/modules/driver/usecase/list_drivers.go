package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	driverdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository/db"
)

func (q *query) ListDrivers(ctx context.Context, in domain.ListDriversInput) ([]domain.DriverOutput, int32, error) {
	db := q.getDB(ctx)
	f := toDBFilter(in.Filter, in.Search)

	total, err := q.q.CountDrivers(ctx, db, driverdb.CountDriversParams{
		OrgID:             in.OrgID,
		LicenseType:       f.licenseType,
		LicenseTypes:      f.licenseTypes,
		Status:            f.status,
		Statuses:          f.statuses,
		BankName:          f.bankName,
		IgnoreIds:         f.ignoreIDs,
		LicenseExpiryFrom: f.licenseExpiryFrom,
		LicenseExpiryTo:   f.licenseExpiryTo,
		CreatedFrom:       f.createdFrom,
		CreatedTo:         f.createdTo,
		Search:            f.search,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListDrivers(ctx, db, driverdb.ListDriversParams{
		OrgID:             in.OrgID,
		LicenseType:       f.licenseType,
		LicenseTypes:      f.licenseTypes,
		Status:            f.status,
		Statuses:          f.statuses,
		BankName:          f.bankName,
		IgnoreIds:         f.ignoreIDs,
		LicenseExpiryFrom: f.licenseExpiryFrom,
		LicenseExpiryTo:   f.licenseExpiryTo,
		CreatedFrom:       f.createdFrom,
		CreatedTo:         f.createdTo,
		Search:            f.search,
		Lmt:               in.Limit,
		Off:               in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.DriverOutput, len(rows))
	for i, row := range rows {
		out[i] = rowToOutput(row)
	}
	return out, int32(total), nil
}
