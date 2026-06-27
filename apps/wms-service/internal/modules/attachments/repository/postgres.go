package repository

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	attachdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
)

type attachmentRepo struct {
	q attachdb.Querier
}

func NewPostgres() domain.AttachmentRepository {
	return &attachmentRepo{q: attachdb.New()}
}

func rowToDomain(row attachdb.Attachment) domain.Attachment {
	return domain.Attachment{
		ID:          row.ID,
		OrgID:       row.OrgID,
		RefID:       row.RefID,
		RefType:     row.RefType,
		Seq:         int(row.Seq),
		URL:         row.Url,
		Name:        row.Name,
		FileType:    row.FileType,
		Size:        row.Size,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		DeletedAt:   row.DeletedAt,
		Version:     int(row.Version),
	}
}

func (r *attachmentRepo) ReplaceAttachments(ctx context.Context, db database.DB, orgID, refID, refType string, items []domain.AttachmentInput) ([]domain.Attachment, error) {
	if err := r.q.DeleteAttachmentsByRef(ctx, db, attachdb.DeleteAttachmentsByRefParams{
		OrgID:   orgID,
		RefID:   refID,
		RefType: refType,
	}); err != nil {
		return nil, err
	}

	result := make([]domain.Attachment, 0, len(items))
	for i, item := range items {
		row, err := r.q.UpsertAttachment(ctx, db, attachdb.UpsertAttachmentParams{
			OrgID:    orgID,
			RefID:    refID,
			RefType:  refType,
			Seq:      int32(i),
			Url:      item.URL,
			Name:     item.Name,
			FileType: item.FileType,
			Size:     item.Size,
		})
		if err != nil {
			return nil, err
		}
		result = append(result, rowToDomain(*row))
	}
	return result, nil
}

func (r *attachmentRepo) ListAttachments(ctx context.Context, db database.DB, orgID, refID, refType string) ([]domain.Attachment, error) {
	rows, err := r.q.ListAttachmentsByRef(ctx, db, attachdb.ListAttachmentsByRefParams{
		OrgID:   orgID,
		RefID:   refID,
		RefType: refType,
	})
	if err != nil {
		return nil, err
	}

	result := make([]domain.Attachment, 0, len(rows))
	for _, row := range rows {
		result = append(result, rowToDomain(row))
	}
	return result, nil
}
