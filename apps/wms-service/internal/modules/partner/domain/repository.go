//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type PartnerRepository interface {
	GetPartnerByID(ctx context.Context, id, orgID string) (*Partner, error)
	InsertPartner(ctx context.Context, p *Partner) (*Partner, error)
	RetryUpdatePartner(ctx context.Context, id, orgID string, mutateFn func(*Partner) error) (*Partner, error)
}
