package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func rowToOutput(row metadatadb.Metadata) domain.MetadataOutput {
	out := domain.MetadataOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Vi:        row.Vi,
		En:        row.En,
		Type:      string(row.Type),
		System:    row.System,
		Abr:       val.DerefStr(row.Abr),
		Group:     val.DerefStr(row.Group),
		No:        row.No,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		Version:   row.Version,
	}
	if row.Priority != nil {
		out.Priority = *row.Priority
	}
	if row.Extra != nil {
		out.Extra = *row.Extra
	}
	return out
}
