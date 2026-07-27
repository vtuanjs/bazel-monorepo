//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type CustomFieldCommandPort interface {
	CreateCustomField(ctx context.Context, in CreateCustomFieldInput) (*CustomFieldOutput, error)
	UpdateCustomField(ctx context.Context, in UpdateCustomFieldInput) (*CustomFieldOutput, error)
	DeleteCustomField(ctx context.Context, in DeleteCustomFieldInput) error
}

type CustomFieldQueryPort interface {
	GetCustomField(ctx context.Context, id, orgID string) (*CustomFieldOutput, error)
	ListCustomFields(ctx context.Context, in ListCustomFieldsInput) ([]CustomFieldOutput, int32, error)
	AllCustomFields(ctx context.Context, in AllCustomFieldsInput) ([]CustomFieldOutput, error)
	AllUnmappedCustomFields(ctx context.Context, in AllUnmappedCustomFieldsInput) ([]CustomFieldOutput, error)
	UniqueCustomField(ctx context.Context, in UniqueCustomFieldInput) (bool, error)
}

type CustomFieldMappingCommandPort interface {
	CreateCustomFieldMapping(ctx context.Context, in CreateCustomFieldMappingInput) (*CustomFieldMappingOutput, error)
	UpdateCustomFieldMapping(ctx context.Context, in UpdateCustomFieldMappingInput) (*CustomFieldMappingOutput, error)
	DeleteCustomFieldMapping(ctx context.Context, in DeleteCustomFieldMappingInput) error
	ResortCustomFieldMapping(ctx context.Context, in ResortCustomFieldMappingInput) (*CustomFieldMappingOutput, error)
}

type CustomFieldMappingQueryPort interface {
	GetCustomFieldMapping(ctx context.Context, id, orgID string) (*CustomFieldMappingOutput, error)
	AllCustomFieldMappings(ctx context.Context, in AllCustomFieldMappingsInput) ([]CustomFieldMappingOutput, error)
}
