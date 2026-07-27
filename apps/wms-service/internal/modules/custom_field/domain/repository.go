//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type CustomFieldRepository interface {
	GetCustomFieldByID(ctx context.Context, id, orgID string) (*CustomField, error)
	InsertCustomField(ctx context.Context, f *CustomField) (*CustomField, error)
	RetryUpdateCustomField(ctx context.Context, id, orgID string, mutateFn func(*CustomField) error) (*CustomField, error)
}

type CustomFieldMappingRepository interface {
	GetCustomFieldMappingByID(ctx context.Context, id, orgID string) (*CustomFieldMapping, error)
	InsertCustomFieldMapping(ctx context.Context, m *CustomFieldMapping) (*CustomFieldMapping, error)
	RetryUpdateCustomFieldMapping(ctx context.Context, id, orgID string, mutateFn func(*CustomFieldMapping) error) (*CustomFieldMapping, error)
	// SyncCustomFieldSnapshot refreshes the denormalised custom-field copy on
	// every mapping referencing the definition. It is a set-based write with no
	// version guard — it touches an arbitrary number of rows and never changes
	// the list structure, so a CAS per row would only add contention.
	SyncCustomFieldSnapshot(ctx context.Context, in SyncCustomFieldSnapshotInput) error
}
