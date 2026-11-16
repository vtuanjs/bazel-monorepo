package domain

import (
	"time"

	attachmentsdomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
)

// AttachmentItemInput describes a single attachment to associate with a partner.
type AttachmentItemInput struct {
	URL      string
	Name     string
	FileType *string
	Size     *int64
}

type CreatePartnerInput struct {
	OrgID       string
	Name        string
	PartnerType PartnerType
	Phone       *string
	Email       *string
	Address     *string
	TaxCode     *string
	Remark      *string
	Attachments []AttachmentItemInput
}

type UpdatePartnerInput struct {
	ID          string
	OrgID       string
	Name        string
	PartnerType PartnerType
	Phone       *string
	Email       *string
	Address     *string
	TaxCode     *string
	Remark      *string
	Attachments []AttachmentItemInput
	Version     int32
}

type DeletePartnerInput struct {
	ID      string
	OrgID   string
	Version int32
}

type ListPartnersInput struct {
	OrgID  string
	Limit  int32
	Offset int32
}

type PartnerOutput struct {
	ID          string
	OrgID       string
	Name        string
	Code        string
	PartnerType PartnerType
	Phone       string
	Email       string
	Address     string
	TaxCode     string
	Remark      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	// Attachments is populated only by Query.GetPartner.
	Attachments []attachmentsdomain.Attachment
}

func ToOutput(p *Partner) *PartnerOutput {
	if p == nil {
		return nil
	}
	return &PartnerOutput{
		ID:          p.ID,
		OrgID:       p.OrgID,
		Name:        p.Name,
		Code:        p.Code,
		PartnerType: p.PartnerType,
		Phone:       derefStr(p.Phone),
		Email:       derefStr(p.Email),
		Address:     derefStr(p.Address),
		TaxCode:     derefStr(p.TaxCode),
		Remark:      derefStr(p.Remark),
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
