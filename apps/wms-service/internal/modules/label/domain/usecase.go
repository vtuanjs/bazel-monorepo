//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type LabelCommandPort interface {
	CreateLabel(ctx context.Context, in CreateLabelInput) (*LabelOutput, error)
	UpdateLabel(ctx context.Context, in UpdateLabelInput) (*LabelOutput, error)
	DeleteLabel(ctx context.Context, in DeleteLabelInput) error
}

type LabelQueryPort interface {
	GetLabel(ctx context.Context, id, orgID string) (*LabelOutput, error)
	ListLabels(ctx context.Context, in ListLabelsInput) ([]LabelOutput, int32, error)
}
