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

// Update replaces the editable field set; the code is immutable. Attachments
// live in the attachments module and are replaced by the caller.
func (p *Partner) Update(in UpdatePartnerInput) {
	p.Name = in.Name
	p.PartnerType = in.PartnerType
	p.Phone = in.Phone
	p.Email = in.Email
	p.Address = in.Address
	p.TaxCode = in.TaxCode
	p.Remark = in.Remark
}

// SoftDelete marks the partner deleted and records who did it.
func (p *Partner) SoftDelete() {
	now := time.Now().UTC()
	p.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (p *Partner) MarkUpdated(actorID string) {
	p.UpdatedAt = time.Now().UTC()
	p.UpdatedByID = actorID
}
