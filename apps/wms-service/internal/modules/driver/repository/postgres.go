package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	driverdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type driverRepo struct {
	db database.Pool
	q  driverdb.Querier
}

func NewPostgres(db database.Pool) domain.DriverRepository {
	return &driverRepo{db: db, q: driverdb.New()}
}

func (r *driverRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func rowToDomain(row driverdb.Driver) domain.Driver {
	d := domain.Driver{
		ID:     row.ID,
		OrgID:  row.OrgID,
		Code:   row.Code,
		UserID: row.UserID,

		Name:              row.Name,
		Phone:             row.Phone,
		Email:             row.Email,
		IDCardNo:          row.IDCardNo,
		IDCardIssuedDate:  row.IDCardIssuedDate,
		IDCardIssuedPlace: row.IDCardIssuedPlace,
		Address:           domain.DecodeAddress(row.Address),
		Avatar:            domain.DecodeAttachment(row.Avatar),

		LicenseNo:         row.LicenseNo,
		LicenseExpiryDate: row.LicenseExpiryDate,

		EmergencyContactPhone: row.EmergencyContactPhone,

		BankAccountNumber: row.BankAccountNumber,
		BankAccountName:   row.BankAccountName,
		BankBranchName:    row.BankBranchName,

		Status:      domain.Status(row.Status),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		DeletedAt:   row.DeletedAt,
		Version:     row.Version,
	}
	if row.LicenseType != nil {
		v := domain.LicenseType(*row.LicenseType)
		d.LicenseType = &v
	}
	if row.BankName != nil {
		v := domain.BankName(*row.BankName)
		d.BankName = &v
	}
	return d
}

func dbLicenseType(t *domain.LicenseType) *driverdb.DriverLicenseType {
	if t == nil {
		return nil
	}
	v := driverdb.DriverLicenseType(*t)
	return &v
}

func dbBankName(b *domain.BankName) *driverdb.DriverBankName {
	if b == nil {
		return nil
	}
	v := driverdb.DriverBankName(*b)
	return &v
}

// duplicateErr translates a unique-index violation into the specific message
// the legacy service produced ("phone already exists", "email already exists",
// "citizen id already exists") instead of one generic duplicate.
//
// The failing index name is read out of the driver's error text rather than by
// type-asserting *pgconn.PgError: app code must not import pgx/pgconn, and
// libs/go/database exposes only the boolean IsUniqueViolation.
func duplicateErr(err error) error {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "uq_drivers_org_phone"):
		return errs.NewDuplicateError("DRIVER_PHONE_ALREADY_EXISTS", "phone number already exists", nil)
	case strings.Contains(msg, "uq_drivers_org_email"):
		return errs.NewDuplicateError("DRIVER_EMAIL_ALREADY_EXISTS", "email already exists", nil)
	case strings.Contains(msg, "uq_drivers_org_id_card_no"):
		return errs.NewDuplicateError("DRIVER_ID_CARD_ALREADY_EXISTS", "citizen id already exists", nil)
	case strings.Contains(msg, "uq_drivers_org_user"):
		return errs.NewDuplicateError("DRIVER_USER_ALREADY_EXISTS", "another driver is already bound to this user", nil)
	}
	return errs.NewDuplicateError("DRIVER_ALREADY_EXISTS", "driver already exists", nil)
}

func (r *driverRepo) GetDriverByID(ctx context.Context, id, orgID string) (*domain.Driver, error) {
	row, err := r.q.GetDriverByID(ctx, r.getDB(ctx), driverdb.GetDriverByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("DRIVER_NOT_FOUND", "driver not found", nil)
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *driverRepo) GetDriverByUserID(ctx context.Context, userID, orgID string) (*domain.Driver, error) {
	row, err := r.q.GetDriverByUserID(ctx, r.getDB(ctx), driverdb.GetDriverByUserIDParams{
		UserID: &userID,
		OrgID:  orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("DRIVER_NOT_FOUND", "driver not found", nil)
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *driverRepo) InsertDriver(ctx context.Context, d *domain.Driver) (*domain.Driver, error) {
	row, err := r.q.InsertDriver(ctx, r.getDB(ctx), driverdb.InsertDriverParams{
		ID:     d.ID,
		OrgID:  d.OrgID,
		Code:   d.Code,
		UserID: d.UserID,

		Name:              d.Name,
		Phone:             d.Phone,
		Email:             d.Email,
		IDCardNo:          d.IDCardNo,
		IDCardIssuedDate:  d.IDCardIssuedDate,
		IDCardIssuedPlace: d.IDCardIssuedPlace,
		Address:           domain.EncodeAddress(d.Address),
		Avatar:            domain.EncodeAttachment(d.Avatar),

		LicenseNo:         d.LicenseNo,
		LicenseExpiryDate: d.LicenseExpiryDate,
		LicenseType:       dbLicenseType(d.LicenseType),

		EmergencyContactPhone: d.EmergencyContactPhone,

		BankName:          dbBankName(d.BankName),
		BankAccountNumber: d.BankAccountNumber,
		BankAccountName:   d.BankAccountName,
		BankBranchName:    d.BankBranchName,

		Status:      driverdb.DriverStatus(d.Status),
		CreatedByID: d.CreatedByID,
		UpdatedByID: d.UpdatedByID,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, duplicateErr(err)
		}
		return nil, err
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *driverRepo) RetryUpdateDriver(ctx context.Context, id, orgID string, mutateFn func(*domain.Driver) error) (*domain.Driver, error) {
	var result *domain.Driver
	err := database.WithRetry(ctx, func() error {
		d, err := r.GetDriverByID(ctx, id, orgID)
		if err != nil {
			return err
		}

		if err := mutateFn(d); err != nil {
			return err
		}

		var updated *driverdb.Driver
		if d.DeletedAt != nil {
			// soft delete path
			updated, err = r.q.DeleteDriver(ctx, r.getDB(ctx), driverdb.DeleteDriverParams{
				UpdatedAt:   d.UpdatedAt,
				DeletedAt:   d.DeletedAt,
				ID:          d.ID,
				OrgID:       d.OrgID,
				UpdatedByID: d.UpdatedByID,
				Version:     d.Version,
				NewVersion:  d.Version + 1,
			})
		} else {
			// update path
			updated, err = r.q.UpdateDriver(ctx, r.getDB(ctx), driverdb.UpdateDriverParams{
				UpdatedAt: d.UpdatedAt,
				ID:        d.ID,
				OrgID:     d.OrgID,

				Name:              d.Name,
				Email:             d.Email,
				IDCardNo:          d.IDCardNo,
				IDCardIssuedDate:  d.IDCardIssuedDate,
				IDCardIssuedPlace: d.IDCardIssuedPlace,
				Address:           domain.EncodeAddress(d.Address),
				Avatar:            domain.EncodeAttachment(d.Avatar),

				LicenseNo:         d.LicenseNo,
				LicenseExpiryDate: d.LicenseExpiryDate,
				LicenseType:       dbLicenseType(d.LicenseType),

				EmergencyContactPhone: d.EmergencyContactPhone,

				BankName:          dbBankName(d.BankName),
				BankAccountNumber: d.BankAccountNumber,
				BankAccountName:   d.BankAccountName,
				BankBranchName:    d.BankBranchName,

				Status:      driverdb.DriverStatus(d.Status),
				UpdatedByID: d.UpdatedByID,
				Version:     d.Version,
				NewVersion:  d.Version + 1,
			})
		}

		if err != nil {
			// UPDATE/DELETE ... RETURNING yields no row when id+version don't match
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConcurrentUpdateError("DRIVER_UPDATE_CONFLICT", "driver was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return duplicateErr(err)
			}
			return err
		}

		mapped := rowToDomain(*updated)
		result = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
