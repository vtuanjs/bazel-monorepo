package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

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
