package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	driverdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository/db"
)

// exportDateLayout is the legacy export's date format (FORMAT_DATE).
const exportDateLayout = "02/01/2006"

// ExportDrivers returns the spreadsheet rows the legacy POST /drivers/export
// produced: code, name, citizen id, phone, licence no, licence class, licence
// expiry — unpaged, same filters as the list.
func (q *query) ExportDrivers(ctx context.Context, in domain.ExportDriversInput) ([][]string, error) {
	db := q.getDB(ctx)
	f := toDBFilter(in.Filter, in.Search)

	rows, err := q.q.ExportDrivers(ctx, db, driverdb.ExportDriversParams{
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
		return nil, err
	}

	out := make([][]string, len(rows))
	for i, row := range rows {
		d := rowToOutput(row)
		out[i] = []string{
			d.Code,
			d.Name,
			d.IDCardNo,
			d.Phone,
			d.LicenseNo,
			d.LicenseType,
			d.LicenseExpiryDate.Format(exportDateLayout),
		}
	}
	return out, nil
}
