//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

// LocationQueryPort is the only port this module exposes — the division
// catalog is read-only.
type LocationQueryPort interface {
	ListProvinces(ctx context.Context) ([]ProvinceOutput, error)
	ListDistricts(ctx context.Context, provinceID string) ([]DistrictOutput, error)
	ListWards(ctx context.Context, districtID string) ([]WardOutput, error)
}
