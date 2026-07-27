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
