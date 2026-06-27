package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// PartnerType mirrors the DB enum partner_type.
type PartnerType string

const (
	PartnerTypeCustomer PartnerType = "CUSTOMER"
	PartnerTypeSupplier PartnerType = "SUPPLIER"
	PartnerTypeBoth     PartnerType = "BOTH"
)

// Partner is the domain aggregate for an external partner (customer/supplier).
type Partner struct {
	ID          string
	OrgID       string
	Name        string
	Code        string
	PartnerType PartnerType
	Phone       *string
	Email       *string
	Address     *string
	TaxCode     *string
	Remark      *string
	CreatedByID string
	UpdatedByID string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	Version     int32
}

// NewPartner builds a fresh Partner aggregate. Version is DB-managed and read back from the row.
func NewPartner(in CreatePartnerInput, code, actorID string) Partner {
	return Partner{
		ID:          idutil.Uuidv7(),
		OrgID:       in.OrgID,
		Name:        in.Name,
		Code:        code,
		PartnerType: in.PartnerType,
		Phone:       in.Phone,
		Email:       in.Email,
		Address:     in.Address,
		TaxCode:     in.TaxCode,
		Remark:      in.Remark,
		CreatedByID: actorID,
		UpdatedByID: actorID,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}
