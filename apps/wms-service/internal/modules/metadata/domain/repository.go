//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type MetadataRepository interface {
	GetMetadataByID(ctx context.Context, id, orgID string) (*Metadata, error)
	InsertMetadata(ctx context.Context, m *Metadata) (*Metadata, error)
	RetryUpdateMetadata(ctx context.Context, id, orgID string, mutateFn func(*Metadata) error) (*Metadata, error)
	// InsertSystemMetadata seeds one system row, ignoring rows that already
	// exist. Reports whether a row was inserted.
	InsertSystemMetadata(ctx context.Context, m *Metadata) (bool, error)
}
