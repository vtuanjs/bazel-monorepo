package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type customFieldRepo struct {
	db database.Pool
	q  customfielddb.Querier
}

// NewPostgres returns the custom field write-path repository.
func NewPostgres(db database.Pool) domain.CustomFieldRepository {
	return &customFieldRepo{db: db, q: customfielddb.New()}
}

func (r *customFieldRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func customFieldToDomain(row customfielddb.CustomField) domain.CustomField {
	return domain.CustomField{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Name:        row.Name,
		Type:        domain.FieldType(row.Type),
		ExtraData:   row.ExtraData,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		DeletedAt:   row.DeletedAt,
		Version:     row.Version,
	}
}

func (r *customFieldRepo) GetCustomFieldByID(ctx context.Context, id, orgID string) (*domain.CustomField, error) {
	row, err := r.q.GetCustomFieldByID(ctx, r.getDB(ctx), customfielddb.GetCustomFieldByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("CUSTOM_FIELD_NOT_FOUND", "custom field not found", nil)
	}
	result := customFieldToDomain(*row)
	return &result, nil
}

func (r *customFieldRepo) InsertCustomField(ctx context.Context, f *domain.CustomField) (*domain.CustomField, error) {
	row, err := r.q.InsertCustomField(ctx, r.getDB(ctx), customfielddb.InsertCustomFieldParams{
		ID:          f.ID,
		OrgID:       f.OrgID,
		Name:        f.Name,
		Type:        customfielddb.CustomFieldType(f.Type),
		ExtraData:   f.ExtraData,
		CreatedByID: f.CreatedByID,
		UpdatedByID: f.UpdatedByID,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("CUSTOM_FIELD_ALREADY_EXISTS", "a custom field with this name already exists for this type", nil)
		}
		return nil, err
	}
	result := customFieldToDomain(*row)
	return &result, nil
}

func (r *customFieldRepo) RetryUpdateCustomField(ctx context.Context, id, orgID string, mutateFn func(*domain.CustomField) error) (*domain.CustomField, error) {
	var result *domain.CustomField
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		f, err := r.GetCustomFieldByID(txCtx, id, orgID)
		if err != nil {
			return err
		}
		if err := mutateFn(f); err != nil {
			return err
		}

		updated, err := r.q.UpdateCustomField(txCtx, transaction.TxFromCtx(txCtx), customfielddb.UpdateCustomFieldParams{
			ID:          f.ID,
			OrgID:       f.OrgID,
			ExtraData:   f.ExtraData,
			DeletedAt:   f.DeletedAt,
			UpdatedByID: f.UpdatedByID,
			Version:     f.Version,
			NewVersion:  f.Version + 1,
		})
		if err != nil {
			// UPDATE ... RETURNING yields no row when id+version don't match.
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("CUSTOM_FIELD_UPDATE_CONFLICT", "custom field was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("CUSTOM_FIELD_ALREADY_EXISTS", "a custom field with this name already exists for this type", nil)
			}
			return err
		}

		mapped := customFieldToDomain(*updated)
		result = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

type customFieldMappingRepo struct {
	db database.Pool
	q  customfielddb.Querier
}

// NewMappingPostgres returns the custom field mapping write-path repository.
func NewMappingPostgres(db database.Pool) domain.CustomFieldMappingRepository {
	return &customFieldMappingRepo{db: db, q: customfielddb.New()}
}

func (r *customFieldMappingRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func mappingToDomain(row customfielddb.CustomFieldMapping) domain.CustomFieldMapping {
	return domain.CustomFieldMapping{
		ID:                    row.ID,
		OrgID:                 row.OrgID,
		Entity:                domain.Entity(row.Entity),
		Type:                  domain.MappingType(row.Type),
		CustomFieldID:         row.CustomFieldID,
		CustomFieldName:       row.CustomFieldName,
		CustomFieldType:       domain.FieldType(row.CustomFieldType),
		CustomFieldExtraData:  row.CustomFieldExtraData,
		DisplayName:           row.DisplayName,
		DisplayOnWeb:          row.DisplayOnWeb,
		DisplayOnMobile:       row.DisplayOnMobile,
		IsAllowMobileModified: row.IsAllowMobileModified,
		IsDisplayOnDocument:   row.IsDisplayOnDocument,
		Required:              row.Required,
		IsHead:                row.IsHead,
		Next:                  row.Next,
		CreatedAt:             row.CreatedAt,
		UpdatedAt:             row.UpdatedAt,
		CreatedByID:           row.CreatedByID,
		UpdatedByID:           row.UpdatedByID,
		DeletedAt:             row.DeletedAt,
		Version:               row.Version,
	}
}

func (r *customFieldMappingRepo) GetCustomFieldMappingByID(ctx context.Context, id, orgID string) (*domain.CustomFieldMapping, error) {
	row, err := r.q.GetCustomFieldMappingByID(ctx, r.getDB(ctx), customfielddb.GetCustomFieldMappingByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("CUSTOM_FIELD_MAPPING_NOT_FOUND", "custom field mapping not found", nil)
	}
	result := mappingToDomain(*row)
	return &result, nil
}

func (r *customFieldMappingRepo) InsertCustomFieldMapping(ctx context.Context, m *domain.CustomFieldMapping) (*domain.CustomFieldMapping, error) {
	row, err := r.q.InsertCustomFieldMapping(ctx, r.getDB(ctx), customfielddb.InsertCustomFieldMappingParams{
		ID:                    m.ID,
		OrgID:                 m.OrgID,
		Entity:                customfielddb.CustomFieldEntity(m.Entity),
		Type:                  customfielddb.CustomFieldMappingType(m.Type),
		CustomFieldID:         m.CustomFieldID,
		CustomFieldName:       m.CustomFieldName,
		CustomFieldType:       customfielddb.CustomFieldType(m.CustomFieldType),
		CustomFieldExtraData:  m.CustomFieldExtraData,
		DisplayName:           m.DisplayName,
		DisplayOnWeb:          m.DisplayOnWeb,
		DisplayOnMobile:       m.DisplayOnMobile,
		IsAllowMobileModified: m.IsAllowMobileModified,
		IsDisplayOnDocument:   m.IsDisplayOnDocument,
		Required:              m.Required,
		IsHead:                m.IsHead,
		Next:                  m.Next,
		CreatedByID:           m.CreatedByID,
		UpdatedByID:           m.UpdatedByID,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("CUSTOM_FIELD_MAPPING_ALREADY_EXISTS", "this custom field is already mapped to the entity", nil)
		}
		return nil, err
	}
	result := mappingToDomain(*row)
	return &result, nil
}

func (r *customFieldMappingRepo) RetryUpdateCustomFieldMapping(ctx context.Context, id, orgID string, mutateFn func(*domain.CustomFieldMapping) error) (*domain.CustomFieldMapping, error) {
	var result *domain.CustomFieldMapping
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		m, err := r.GetCustomFieldMappingByID(txCtx, id, orgID)
		if err != nil {
			return err
		}
		if err := mutateFn(m); err != nil {
			return err
		}

		updated, err := r.q.UpdateCustomFieldMapping(txCtx, transaction.TxFromCtx(txCtx), customfielddb.UpdateCustomFieldMappingParams{
			ID:                    m.ID,
			OrgID:                 m.OrgID,
			CustomFieldName:       m.CustomFieldName,
			CustomFieldType:       customfielddb.CustomFieldType(m.CustomFieldType),
			CustomFieldExtraData:  m.CustomFieldExtraData,
			DisplayName:           m.DisplayName,
			DisplayOnWeb:          m.DisplayOnWeb,
			DisplayOnMobile:       m.DisplayOnMobile,
			IsAllowMobileModified: m.IsAllowMobileModified,
			IsDisplayOnDocument:   m.IsDisplayOnDocument,
			Required:              m.Required,
			IsHead:                m.IsHead,
			Next:                  m.Next,
			DeletedAt:             m.DeletedAt,
			UpdatedByID:           m.UpdatedByID,
			Version:               m.Version,
			NewVersion:            m.Version + 1,
		})
		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("CUSTOM_FIELD_MAPPING_UPDATE_CONFLICT", "custom field mapping was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("CUSTOM_FIELD_MAPPING_ALREADY_EXISTS", "this custom field is already mapped to the entity", nil)
			}
			return err
		}

		mapped := mappingToDomain(*updated)
		result = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *customFieldMappingRepo) SyncCustomFieldSnapshot(ctx context.Context, in domain.SyncCustomFieldSnapshotInput) error {
	return r.q.SyncCustomFieldSnapshot(ctx, r.getDB(ctx), customfielddb.SyncCustomFieldSnapshotParams{
		OrgID:                in.OrgID,
		CustomFieldID:        in.CustomFieldID,
		CustomFieldName:      in.Name,
		CustomFieldType:      customfielddb.CustomFieldType(in.Type),
		CustomFieldExtraData: in.ExtraData,
		UpdatedByID:          &in.ActorID,
	})
}
