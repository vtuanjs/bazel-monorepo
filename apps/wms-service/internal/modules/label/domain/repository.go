//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type LabelRepository interface {
	GetLabelByID(ctx context.Context, id, orgID string) (*Label, error)
	InsertLabel(ctx context.Context, label *Label) (*Label, error)
	RetryUpdateLabel(ctx context.Context, id, orgID string, mutateFn func(*Label) error) (*Label, error)
}
