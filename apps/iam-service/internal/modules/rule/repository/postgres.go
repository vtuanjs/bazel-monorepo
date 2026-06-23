package repository

import (
	"context"
	"errors"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	ruledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/db"
)

type ruleRepo struct {
	db database.Pool
	q  ruledb.Querier
}

func NewPostgres(db database.Pool) domain.RuleRepository {
	return &ruleRepo{db: db, q: ruledb.New()}
}

func (r *ruleRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func ptrBytes(b []byte) *[]byte {
	if len(b) == 0 {
		return nil
	}
	return &b
}

func labelRowToDomain(id, key, name string, description *string, resultStrategy string, defaultOutput *[]byte, createdByID, updatedByID *string, createdAt time.Time, updatedAt, deletedAt *time.Time, version int32) domain.RuleLabel {
	var ua time.Time
	if updatedAt != nil {
		ua = *updatedAt
	}
	var out []byte
	if defaultOutput != nil {
		out = *defaultOutput
	}
	return domain.RuleLabel{
		ID:             id,
		Key:            key,
		Name:           name,
		Description:    val.DerefStr(description, ""),
		ResultStrategy: resultStrategy,
		DefaultOutput:  out,
		CreatedByID:    val.DerefStr(createdByID, ""),
		UpdatedByID:    val.DerefStr(updatedByID, ""),
		CreatedAt:      createdAt,
		UpdatedAt:      ua,
		DeletedAt:      deletedAt,
		Version:        version,
	}
}

func ruleRowToDomain(id, labelID string, tenantID *string, priority int32, conditionExpr, outputExpr string, enabled bool, description *string, clauses *[]byte, createdByID, updatedByID *string, createdAt time.Time, updatedAt, deletedAt *time.Time, version int32) domain.Rule {
	var ua time.Time
	if updatedAt != nil {
		ua = *updatedAt
	}
	var cl []byte
	if clauses != nil {
		cl = *clauses
	}
	return domain.Rule{
		ID:            id,
		LabelID:       labelID,
		TenantID:      tenantID,
		Priority:      priority,
		ConditionExpr: conditionExpr,
		OutputExpr:    outputExpr,
		Enabled:       enabled,
		Description:   val.DerefStr(description, ""),
		Clauses:       cl,
		CreatedByID:   val.DerefStr(createdByID, ""),
		UpdatedByID:   val.DerefStr(updatedByID, ""),
		CreatedAt:     createdAt,
		UpdatedAt:     ua,
		DeletedAt:     deletedAt,
		Version:       version,
	}
}

func fieldRowToDomain(id, labelID, key, name, fieldType string, options *[]byte, required bool, sortOrder int32, createdByID, updatedByID *string, createdAt time.Time, updatedAt, deletedAt *time.Time, version int32) domain.RuleLabelField {
	var ua time.Time
	if updatedAt != nil {
		ua = *updatedAt
	}
	var opts []byte
	if options != nil {
		opts = *options
	}
	return domain.RuleLabelField{
		ID:          id,
		LabelID:     labelID,
		Key:         key,
		Name:        name,
		FieldType:   fieldType,
		Options:     opts,
		Required:    required,
		SortOrder:   sortOrder,
		CreatedByID: val.DerefStr(createdByID, ""),
		UpdatedByID: val.DerefStr(updatedByID, ""),
		CreatedAt:   createdAt,
		UpdatedAt:   ua,
		DeletedAt:   deletedAt,
		Version:     version,
	}
}

// ── RuleLabel aggregate ───────────────────────────────────────────

func (r *ruleRepo) GetRuleLabelByID(ctx context.Context, id string) (*domain.RuleLabel, error) {
	row, err := r.q.GetRuleLabelByID(ctx, r.getDB(ctx), ruledb.GetRuleLabelByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("RULE_LABEL_NOT_FOUND", "rule label not found", nil)
	}
	res := labelRowToDomain(row.ID, row.Key, row.Name, row.Description, row.ResultStrategy, row.DefaultOutput, row.CreatedByID, row.UpdatedByID, row.CreatedAt, row.UpdatedAt, row.DeletedAt, row.Version)
	return &res, nil
}

func (r *ruleRepo) InsertRuleLabel(ctx context.Context, l *domain.RuleLabel) (*domain.RuleLabel, error) {
	row, err := r.q.SaveRuleLabel(ctx, r.getDB(ctx), ruledb.SaveRuleLabelParams{
		ID:             l.ID,
		Key:            l.Key,
		Name:           l.Name,
		Description:    val.PtrStr(l.Description),
		ResultStrategy: l.ResultStrategy,
		DefaultOutput:  ptrBytes(l.DefaultOutput),
		CreatedByID:    val.PtrStr(l.CreatedByID),
		UpdatedByID:    val.PtrStr(l.UpdatedByID),
		DeletedAt:      l.DeletedAt,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("RULE_LABEL_KEY_ALREADY_EXISTS", "rule label key already exists", nil)
		}
		return nil, err
	}
	res := labelRowToDomain(row.ID, row.Key, row.Name, row.Description, row.ResultStrategy, row.DefaultOutput, row.CreatedByID, row.UpdatedByID, row.CreatedAt, row.UpdatedAt, row.DeletedAt, row.Version)
	return &res, nil
}

func (r *ruleRepo) RetryUpdateRuleLabel(ctx context.Context, id string, mutateFn func(*domain.RuleLabel) error) (*domain.RuleLabel, error) {
	var result *domain.RuleLabel
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		l, err := r.GetRuleLabelByID(txCtx, id)
		if err != nil {
			return err
		}
		if err := mutateFn(l); err != nil {
			return err
		}
		tx := transaction.TxFromCtx(txCtx)
		updated, err := r.q.UpdateRuleLabel(txCtx, tx, ruledb.UpdateRuleLabelParams{
			ID:             l.ID,
			Name:           l.Name,
			Description:    val.PtrStr(l.Description),
			ResultStrategy: l.ResultStrategy,
			DefaultOutput:  ptrBytes(l.DefaultOutput),
			UpdatedByID:    val.PtrStr(l.UpdatedByID),
			DeletedAt:      l.DeletedAt,
			Version:        l.Version,
		})
		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("RULE_LABEL_UPDATE_CONFLICT", "rule label was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("RULE_LABEL_KEY_ALREADY_EXISTS", "rule label key already exists", nil)
			}
			return err
		}
		res := labelRowToDomain(updated.ID, updated.Key, updated.Name, updated.Description, updated.ResultStrategy, updated.DefaultOutput, updated.CreatedByID, updated.UpdatedByID, updated.CreatedAt, updated.UpdatedAt, updated.DeletedAt, updated.Version)
		result = &res
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ── Rule aggregate ────────────────────────────────────────────────

func (r *ruleRepo) GetRuleByID(ctx context.Context, id string) (*domain.Rule, error) {
	row, err := r.q.GetRuleByID(ctx, r.getDB(ctx), ruledb.GetRuleByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("RULE_NOT_FOUND", "rule not found", nil)
	}
	res := ruleRowToDomain(row.ID, row.LabelID, row.TenantID, row.Priority, row.ConditionExpr, row.OutputExpr, row.Enabled, row.Description, row.ClausesJson, row.CreatedByID, row.UpdatedByID, row.CreatedAt, row.UpdatedAt, row.DeletedAt, row.Version)
	return &res, nil
}

func (r *ruleRepo) InsertRule(ctx context.Context, ru *domain.Rule) (*domain.Rule, error) {
	row, err := r.q.SaveRule(ctx, r.getDB(ctx), ruledb.SaveRuleParams{
		ID:            ru.ID,
		LabelID:       ru.LabelID,
		TenantID:      ru.TenantID,
		Priority:      ru.Priority,
		ConditionExpr: ru.ConditionExpr,
		OutputExpr:    ru.OutputExpr,
		Enabled:       ru.Enabled,
		Description:   val.PtrStr(ru.Description),
		ClausesJson:   ptrBytes(ru.Clauses),
		CreatedByID:   val.PtrStr(ru.CreatedByID),
		UpdatedByID:   val.PtrStr(ru.UpdatedByID),
		DeletedAt:     ru.DeletedAt,
	})
	if err != nil {
		return nil, err
	}
	res := ruleRowToDomain(row.ID, row.LabelID, row.TenantID, row.Priority, row.ConditionExpr, row.OutputExpr, row.Enabled, row.Description, row.ClausesJson, row.CreatedByID, row.UpdatedByID, row.CreatedAt, row.UpdatedAt, row.DeletedAt, row.Version)
	return &res, nil
}

func (r *ruleRepo) RetryUpdateRule(ctx context.Context, id string, mutateFn func(*domain.Rule) error) (*domain.Rule, error) {
	var result *domain.Rule
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		ru, err := r.GetRuleByID(txCtx, id)
		if err != nil {
			return err
		}
		if err := mutateFn(ru); err != nil {
			return err
		}
		tx := transaction.TxFromCtx(txCtx)
		updated, err := r.q.UpdateRule(txCtx, tx, ruledb.UpdateRuleParams{
			ID:            ru.ID,
			TenantID:      ru.TenantID,
			Priority:      ru.Priority,
			ConditionExpr: ru.ConditionExpr,
			OutputExpr:    ru.OutputExpr,
			Enabled:       ru.Enabled,
			Description:   val.PtrStr(ru.Description),
			ClausesJson:   ptrBytes(ru.Clauses),
			UpdatedByID:   val.PtrStr(ru.UpdatedByID),
			DeletedAt:     ru.DeletedAt,
			Version:       ru.Version,
		})
		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("RULE_UPDATE_CONFLICT", "rule was updated by another transaction, please retry", nil)
			}
			return err
		}
		res := ruleRowToDomain(updated.ID, updated.LabelID, updated.TenantID, updated.Priority, updated.ConditionExpr, updated.OutputExpr, updated.Enabled, updated.Description, updated.ClausesJson, updated.CreatedByID, updated.UpdatedByID, updated.CreatedAt, updated.UpdatedAt, updated.DeletedAt, updated.Version)
		result = &res
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ── RuleLabelField aggregate ──────────────────────────────────────

func (r *ruleRepo) GetRuleLabelFieldByID(ctx context.Context, id string) (*domain.RuleLabelField, error) {
	row, err := r.q.GetRuleLabelFieldByID(ctx, r.getDB(ctx), ruledb.GetRuleLabelFieldByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("RULE_FIELD_NOT_FOUND", "rule label field not found", nil)
	}
	res := fieldRowToDomain(row.ID, row.LabelID, row.Key, row.Name, row.FieldType, row.Options, row.Required, row.SortOrder, row.CreatedByID, row.UpdatedByID, row.CreatedAt, row.UpdatedAt, row.DeletedAt, row.Version)
	return &res, nil
}

func (r *ruleRepo) InsertRuleLabelField(ctx context.Context, f *domain.RuleLabelField) (*domain.RuleLabelField, error) {
	row, err := r.q.SaveRuleLabelField(ctx, r.getDB(ctx), ruledb.SaveRuleLabelFieldParams{
		ID:          f.ID,
		LabelID:     f.LabelID,
		Key:         f.Key,
		Name:        f.Name,
		FieldType:   f.FieldType,
		Options:     ptrBytes(f.Options),
		Required:    f.Required,
		SortOrder:   f.SortOrder,
		CreatedByID: val.PtrStr(f.CreatedByID),
		UpdatedByID: val.PtrStr(f.UpdatedByID),
		DeletedAt:   f.DeletedAt,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("RULE_FIELD_KEY_ALREADY_EXISTS", "field key already exists for this label", nil)
		}
		return nil, err
	}
	res := fieldRowToDomain(row.ID, row.LabelID, row.Key, row.Name, row.FieldType, row.Options, row.Required, row.SortOrder, row.CreatedByID, row.UpdatedByID, row.CreatedAt, row.UpdatedAt, row.DeletedAt, row.Version)
	return &res, nil
}

func (r *ruleRepo) RetryUpdateRuleLabelField(ctx context.Context, id string, mutateFn func(*domain.RuleLabelField) error) (*domain.RuleLabelField, error) {
	var result *domain.RuleLabelField
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		f, err := r.GetRuleLabelFieldByID(txCtx, id)
		if err != nil {
			return err
		}
		if err := mutateFn(f); err != nil {
			return err
		}
		tx := transaction.TxFromCtx(txCtx)
		updated, err := r.q.UpdateRuleLabelField(txCtx, tx, ruledb.UpdateRuleLabelFieldParams{
			ID:          f.ID,
			Name:        f.Name,
			FieldType:   f.FieldType,
			Options:     ptrBytes(f.Options),
			Required:    f.Required,
			SortOrder:   f.SortOrder,
			UpdatedByID: val.PtrStr(f.UpdatedByID),
			DeletedAt:   f.DeletedAt,
			Version:     f.Version,
		})
		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("RULE_FIELD_UPDATE_CONFLICT", "field was updated by another transaction, please retry", nil)
			}
			return err
		}
		res := fieldRowToDomain(updated.ID, updated.LabelID, updated.Key, updated.Name, updated.FieldType, updated.Options, updated.Required, updated.SortOrder, updated.CreatedByID, updated.UpdatedByID, updated.CreatedAt, updated.UpdatedAt, updated.DeletedAt, updated.Version)
		result = &res
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *ruleRepo) ListRuleLabelFields(ctx context.Context, labelID string) ([]domain.RuleLabelField, error) {
	rows, err := r.q.ListRuleLabelFields(ctx, r.getDB(ctx), ruledb.ListRuleLabelFieldsParams{LabelID: labelID})
	if err != nil {
		return nil, err
	}
	out := make([]domain.RuleLabelField, len(rows))
	for i, row := range rows {
		out[i] = fieldRowToDomain(row.ID, row.LabelID, row.Key, row.Name, row.FieldType, row.Options, row.Required, row.SortOrder, row.CreatedByID, row.UpdatedByID, row.CreatedAt, row.UpdatedAt, row.DeletedAt, row.Version)
	}
	return out, nil
}
