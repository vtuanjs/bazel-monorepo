package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/domain"
	partnerdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

type partnerRepo struct {
	db database.Pool
	q  partnerdb.Querier
}

func NewPostgres(db database.Pool) domain.PartnerRepository {
	return &partnerRepo{db: db, q: partnerdb.New()}
}

func (r *partnerRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func rowToDomain(row partnerdb.Partner) domain.Partner {
	return domain.Partner{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Name:        row.Name,
		Code:        row.Code,
		PartnerType: domain.PartnerType(row.PartnerType),
		Phone:       row.Phone,
		Email:       row.Email,
		Address:     row.Address,
		TaxCode:     row.TaxCode,
		Remark:      row.Remark,
		CreatedByID: val.DerefStr(row.CreatedByID),
		UpdatedByID: val.DerefStr(row.UpdatedByID),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
		Version:     row.Version,
	}
}

func (r *partnerRepo) GetPartnerByID(ctx context.Context, id, orgID string) (*domain.Partner, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetPartnerByID(ctx, db, partnerdb.GetPartnerByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("PARTNER_NOT_FOUND", "partner not found", nil)
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *partnerRepo) InsertPartner(ctx context.Context, p *domain.Partner) (*domain.Partner, error) {
	db := r.getDB(ctx)
	row, err := r.q.InsertPartner(ctx, db, partnerdb.InsertPartnerParams{
		ID:          p.ID,
		OrgID:       p.OrgID,
		Name:        p.Name,
		Code:        p.Code,
		PartnerType: partnerdb.PartnerType(p.PartnerType),
		Phone:       p.Phone,
		Email:       p.Email,
		Address:     p.Address,
		TaxCode:     p.TaxCode,
		Remark:      p.Remark,
		CreatedByID: val.PtrStr(p.CreatedByID),
		UpdatedByID: val.PtrStr(p.UpdatedByID),
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("PARTNER_CODE_ALREADY_EXISTS", "partner code already exists in this org", nil)
		}
		return nil, err
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *partnerRepo) RetryUpdatePartner(ctx context.Context, id, orgID string, mutateFn func(*domain.Partner) error) (*domain.Partner, error) {
	var result *domain.Partner
	err := database.WithRetry(ctx, func() error {
		p, err := r.GetPartnerByID(ctx, id, orgID)
		if err != nil {
			return err
		}

		if err := mutateFn(p); err != nil {
			return err
		}

		var updated *partnerdb.Partner
		if p.DeletedAt != nil {
			updated, err = r.q.DeletePartner(ctx, r.getDB(ctx), partnerdb.DeletePartnerParams{
				UpdatedAt:   p.UpdatedAt,
				DeletedAt:   p.DeletedAt,
				ID:          p.ID,
				OrgID:       p.OrgID,
				UpdatedByID: val.PtrStr(p.UpdatedByID),
				Version:     p.Version,
				NewVersion:  p.Version + 1,
			})
		} else {
			updated, err = r.q.UpdatePartner(ctx, r.getDB(ctx), partnerdb.UpdatePartnerParams{
				UpdatedAt:   p.UpdatedAt,
				ID:          p.ID,
				OrgID:       p.OrgID,
				Name:        p.Name,
				PartnerType: partnerdb.PartnerType(p.PartnerType),
				Phone:       p.Phone,
				Email:       p.Email,
				Address:     p.Address,
				TaxCode:     p.TaxCode,
				Remark:      p.Remark,
				UpdatedByID: val.PtrStr(p.UpdatedByID),
				Version:     p.Version,
				NewVersion:  p.Version + 1,
			})
		}

		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConcurrentUpdateError("PARTNER_UPDATE_CONFLICT", "partner was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("PARTNER_CODE_ALREADY_EXISTS", "partner code already exists in this org", nil)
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
