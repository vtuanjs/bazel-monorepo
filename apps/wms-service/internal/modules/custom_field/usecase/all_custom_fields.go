package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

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
