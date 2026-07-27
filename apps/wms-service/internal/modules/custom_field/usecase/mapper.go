package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func customFieldRowToOutput(row customfielddb.CustomField) domain.CustomFieldOutput {
	out := domain.CustomFieldOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Type:      string(row.Type),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		Version:   row.Version,
	}
	if row.ExtraData != nil {
		out.ExtraData = *row.ExtraData
	}
	return out
}

func mappingRowToOutput(row customfielddb.CustomFieldMapping) domain.CustomFieldMappingOutput {
	out := domain.CustomFieldMappingOutput{
		ID:                    row.ID,
		OrgID:                 row.OrgID,
		Entity:                string(row.Entity),
		Type:                  string(row.Type),
		CustomFieldID:         row.CustomFieldID,
		CustomFieldName:       row.CustomFieldName,
		CustomFieldType:       string(row.CustomFieldType),
		DisplayName:           row.DisplayName,
		DisplayOnWeb:          row.DisplayOnWeb,
		DisplayOnMobile:       row.DisplayOnMobile,
		IsAllowMobileModified: row.IsAllowMobileModified,
		IsDisplayOnDocument:   row.IsDisplayOnDocument,
		Required:              row.Required,
		IsHead:                row.IsHead,
		Next:                  val.DerefStr(row.Next),
		CreatedAt:             row.CreatedAt,
		UpdatedAt:             row.UpdatedAt,
		Version:               row.Version,
	}
	if row.CustomFieldExtraData != nil {
		out.CustomFieldExtraData = *row.CustomFieldExtraData
	}
	return out
}

func mappingRowToDomain(row customfielddb.CustomFieldMapping) domain.CustomFieldMapping {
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

func customFieldRowToDomain(row customfielddb.CustomField) domain.CustomField {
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

// optionalStr returns nil for an empty string so a dynamic filter skips the
// clause entirely rather than matching on '%%'.
func optionalStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// dbFieldType converts an optional domain type filter into the sqlc enum
// pointer the dynamic filter expects; nil means "no type filter".
func dbFieldType(t *domain.FieldType) *customfielddb.CustomFieldType {
	if t == nil {
		return nil
	}
	v := customfielddb.CustomFieldType(*t)
	return &v
}

func dbMappingType(t *domain.MappingType) *customfielddb.CustomFieldMappingType {
	if t == nil {
		return nil
	}
	v := customfielddb.CustomFieldMappingType(*t)
	return &v
}
