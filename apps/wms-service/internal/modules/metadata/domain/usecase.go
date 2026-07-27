//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type MetadataCommandPort interface {
	CreateMetadata(ctx context.Context, in CreateMetadataInput) (*MetadataOutput, error)
	UpdateMetadata(ctx context.Context, in UpdateMetadataInput) (*MetadataOutput, error)
	DeleteMetadata(ctx context.Context, in DeleteMetadataInput) error
	ResyncMetadata(ctx context.Context, in ResyncMetadataInput) (int32, error)
}

type MetadataQueryPort interface {
	GetMetadata(ctx context.Context, id, orgID string) (*MetadataOutput, error)
	ListMetadata(ctx context.Context, in ListMetadataInput) ([]MetadataOutput, int32, error)
	AllMetadata(ctx context.Context, in AllMetadataInput) ([]MetadataOutput, error)
}
