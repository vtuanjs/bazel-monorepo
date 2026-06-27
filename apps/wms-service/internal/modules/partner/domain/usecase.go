//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type PartnerCommandPort interface {
	CreatePartner(ctx context.Context, in CreatePartnerInput) (*PartnerOutput, error)
	UpdatePartner(ctx context.Context, in UpdatePartnerInput) (*PartnerOutput, error)
	DeletePartner(ctx context.Context, in DeletePartnerInput) error
}

type PartnerQueryPort interface {
	GetPartner(ctx context.Context, id, orgID string) (*PartnerOutput, error)
	ListPartners(ctx context.Context, in ListPartnersInput) ([]PartnerOutput, int32, error)
}
