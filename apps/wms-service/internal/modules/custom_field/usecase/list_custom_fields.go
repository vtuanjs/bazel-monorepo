package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
)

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
