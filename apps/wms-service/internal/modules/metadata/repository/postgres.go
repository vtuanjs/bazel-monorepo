package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type metadataRepo struct {
	db database.Pool
	q  metadatadb.Querier
}

func NewPostgres(db database.Pool) domain.MetadataRepository {
	return &metadataRepo{db: db, q: metadatadb.New()}
}

func (r *metadataRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func rowToDomain(row metadatadb.Metadata) domain.Metadata {
	return domain.Metadata{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Vi:          row.Vi,
		En:          row.En,
		Type:        domain.Type(row.Type),
		System:      row.System,
		Abr:         row.Abr,
		Priority:    row.Priority,
		Group:       row.Group,
		No:          row.No,
		Extra:       row.Extra,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		DeletedAt:   row.DeletedAt,
		Version:     row.Version,
	}
}

func (r *metadataRepo) GetMetadataByID(ctx context.Context, id, orgID string) (*domain.Metadata, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetMetadataByID(ctx, db, metadatadb.GetMetadataByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("METADATA_NOT_FOUND", "metadata not found", nil)
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *metadataRepo) InsertMetadata(ctx context.Context, m *domain.Metadata) (*domain.Metadata, error) {
	db := r.getDB(ctx)
	row, err := r.q.InsertMetadata(ctx, db, metadatadb.InsertMetadataParams{
		ID:          m.ID,
		OrgID:       m.OrgID,
		Vi:          m.Vi,
		En:          m.En,
		Type:        metadatadb.MetadataType(m.Type),
		System:      m.System,
		Abr:         m.Abr,
		Priority:    m.Priority,
		GroupName:   m.Group,
		No:          m.No,
		Extra:       m.Extra,
		CreatedByID: m.CreatedByID,
		UpdatedByID: m.UpdatedByID,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("METADATA_ALREADY_EXISTS", "metadata name already exists for this type", nil)
		}
		return nil, err
	}
	result := rowToDomain(*row)
	return &result, nil
}

// InsertSystemMetadata seeds one system row. The query is ON CONFLICT DO
// NOTHING, so an already-seeded row yields no row and reports false rather
// than erroring — that is what makes ResyncMetadata idempotent.
func (r *metadataRepo) InsertSystemMetadata(ctx context.Context, m *domain.Metadata) (bool, error) {
	db := r.getDB(ctx)
	row, err := r.q.InsertSystemMetadata(ctx, db, metadatadb.InsertSystemMetadataParams{
		ID:          m.ID,
		OrgID:       m.OrgID,
		Vi:          m.Vi,
		En:          m.En,
		Type:        metadatadb.MetadataType(m.Type),
		Abr:         m.Abr,
		Priority:    m.Priority,
		GroupName:   m.Group,
		No:          m.No,
		CreatedByID: m.CreatedByID,
		UpdatedByID: m.UpdatedByID,
	})
	if err != nil {
		// INSERT ... ON CONFLICT DO NOTHING RETURNING yields no row when the
		// entry already exists; that is a skip, not a failure.
		if errors.Is(err, database.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return row != nil, nil
}

func (r *metadataRepo) RetryUpdateMetadata(ctx context.Context, id, orgID string, mutateFn func(*domain.Metadata) error) (*domain.Metadata, error) {
	var result *domain.Metadata
	err := database.WithRetry(ctx, func() error {
		m, err := r.GetMetadataByID(ctx, id, orgID)
		if err != nil {
			return err
		}

		if err := mutateFn(m); err != nil {
			return err
		}

		var updated *metadatadb.Metadata
		if m.DeletedAt != nil {
			// soft delete path
			updated, err = r.q.DeleteMetadata(ctx, r.getDB(ctx), metadatadb.DeleteMetadataParams{
				UpdatedAt:   m.UpdatedAt,
				DeletedAt:   m.DeletedAt,
				ID:          m.ID,
				OrgID:       m.OrgID,
				UpdatedByID: m.UpdatedByID,
				Version:     m.Version,
				NewVersion:  m.Version + 1,
			})
		} else {
			// update path
			updated, err = r.q.UpdateMetadata(ctx, r.getDB(ctx), metadatadb.UpdateMetadataParams{
				UpdatedAt:   m.UpdatedAt,
				ID:          m.ID,
				OrgID:       m.OrgID,
				Vi:          m.Vi,
				En:          m.En,
				Abr:         m.Abr,
				Priority:    m.Priority,
				GroupName:   m.Group,
				Extra:       m.Extra,
				UpdatedByID: m.UpdatedByID,
				Version:     m.Version,
				NewVersion:  m.Version + 1,
			})
		}

		if err != nil {
			// UPDATE/DELETE ... RETURNING yields no row when id+version don't match
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConcurrentUpdateError("METADATA_UPDATE_CONFLICT", "metadata was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("METADATA_ALREADY_EXISTS", "metadata name already exists for this type", nil)
			}
			return err
		}

		mapped := rowToDomain(*updated)
		result = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
