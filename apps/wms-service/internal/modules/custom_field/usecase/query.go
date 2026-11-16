package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetCustomField(ctx context.Context, id, orgID string) (*domain.CustomFieldOutput, error) {
	row, err := q.q.GetCustomFieldByID(ctx, q.getDB(ctx), customfielddb.GetCustomFieldByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("CUSTOM_FIELD_NOT_FOUND", "custom field not found", nil)
	}
	out := customFieldRowToOutput(*row)
	return &out, nil
}

// UniqueCustomField reports whether a (type, name) pair is still free, so the
// form can validate before submitting. Legacy checked the composite Mongo `_id`
// for existence; here it is the same case-insensitive (org, type, name) key the
// unique index enforces.
func (q *query) UniqueCustomField(ctx context.Context, in domain.UniqueCustomFieldInput) (bool, error) {
	if !in.Type.Valid() {
		return false, errs.NewValidationError("CUSTOM_FIELD_INVALID_TYPE", "unknown custom field type", nil)
	}
	count, err := q.q.CountCustomFieldsByName(ctx, q.getDB(ctx), customfielddb.CountCustomFieldsByNameParams{
		OrgID: in.OrgID,
		Type:  customfielddb.CustomFieldType(in.Type),
		Name:  in.Name,
	})
	if err != nil {
		return false, err
	}
	return count == 0, nil
}

func (q *query) ListCustomFields(ctx context.Context, in domain.ListCustomFieldsInput) ([]domain.CustomFieldOutput, int32, error) {
	db := q.getDB(ctx)
	typeFilter := dbFieldType(in.Type)
	search := optionalStr(in.Search)

	total, err := q.q.CountCustomFields(ctx, db, customfielddb.CountCustomFieldsParams{
		OrgID:  in.OrgID,
		Type:   typeFilter,
		Search: search,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListCustomFields(ctx, db, customfielddb.ListCustomFieldsParams{
		OrgID:  in.OrgID,
		Type:   typeFilter,
		Search: search,
		Lmt:    in.Limit,
		Off:    in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.CustomFieldOutput, len(rows))
	for i, row := range rows {
		out[i] = customFieldRowToOutput(row)
	}
	return out, int32(total), nil
}

func (q *query) AllCustomFields(ctx context.Context, in domain.AllCustomFieldsInput) ([]domain.CustomFieldOutput, error) {
	rows, err := q.q.AllCustomFields(ctx, q.getDB(ctx), customfielddb.AllCustomFieldsParams{
		OrgID:  in.OrgID,
		Type:   dbFieldType(in.Type),
		Search: optionalStr(in.Search),
	})
	if err != nil {
		return nil, err
	}

	out := make([]domain.CustomFieldOutput, len(rows))
	for i, row := range rows {
		out[i] = customFieldRowToOutput(row)
	}
	return out, nil
}

// AllUnmappedCustomFields lists the definitions not yet attached to an entity —
// the picker behind "add a field to this document".
//
// Signature mappings only ever carry SIGNATURE fields, so the request's mapping
// type decides whether SIGNATURE definitions are the only candidates or the
// only exclusions.
func (q *query) AllUnmappedCustomFields(ctx context.Context, in domain.AllUnmappedCustomFieldsInput) ([]domain.CustomFieldOutput, error) {
	if !in.Entity.Valid() {
		return nil, errs.NewValidationError("CUSTOM_FIELD_MAPPING_INVALID_ENTITY", "unknown entity", nil)
	}
	mappingType := in.MappingType
	if mappingType == "" {
		mappingType = domain.MappingTypeField
	}
	if !mappingType.Valid() {
		return nil, errs.NewValidationError("CUSTOM_FIELD_MAPPING_INVALID_TYPE", "unknown mapping type", nil)
	}

	signature := mappingType == domain.MappingTypeSignature
	rows, err := q.q.AllUnmappedCustomFields(ctx, q.getDB(ctx), customfielddb.AllUnmappedCustomFieldsParams{
		OrgID:            in.OrgID,
		Entity:           customfielddb.CustomFieldEntity(in.Entity),
		SignatureOnly:    signature,
		ExcludeSignature: !signature,
	})
	if err != nil {
		return nil, err
	}

	out := make([]domain.CustomFieldOutput, len(rows))
	for i, row := range rows {
		out[i] = customFieldRowToOutput(row)
	}
	return out, nil
}

func (q *query) GetCustomFieldMapping(ctx context.Context, id, orgID string) (*domain.CustomFieldMappingOutput, error) {
	row, err := q.q.GetCustomFieldMappingByID(ctx, q.getDB(ctx), customfielddb.GetCustomFieldMappingByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("CUSTOM_FIELD_MAPPING_NOT_FOUND", "custom field mapping not found", nil)
	}
	out := mappingRowToOutput(*row)
	return &out, nil
}

// AllCustomFieldMappings returns one entity's mappings in display order.
//
// The order lives in the is_head/next linked list rather than a sort column, so
// the rows come back in creation order and are re-linked here.
func (q *query) AllCustomFieldMappings(ctx context.Context, in domain.AllCustomFieldMappingsInput) ([]domain.CustomFieldMappingOutput, error) {
	if !in.Entity.Valid() {
		return nil, errs.NewValidationError("CUSTOM_FIELD_MAPPING_INVALID_ENTITY", "unknown entity", nil)
	}

	rows, err := q.q.AllCustomFieldMappings(ctx, q.getDB(ctx), customfielddb.AllCustomFieldMappingsParams{
		OrgID:      in.OrgID,
		Entity:     customfielddb.CustomFieldEntity(in.Entity),
		Type:       dbMappingType(in.Type),
		Search:     optionalStr(in.Search),
		MobileOnly: in.MobileOnly,
	})
	if err != nil {
		return nil, err
	}

	ordered := orderByList(rows)
	out := make([]domain.CustomFieldMappingOutput, len(ordered))
	for i, row := range ordered {
		out[i] = mappingRowToOutput(row)
	}
	return out, nil
}
