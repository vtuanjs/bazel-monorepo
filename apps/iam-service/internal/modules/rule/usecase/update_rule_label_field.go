package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
)

func (c *command) UpdateRuleLabelField(ctx context.Context, in domain.UpdateRuleLabelFieldInput) (*domain.RuleLabelFieldOutput, error) {
	if !domain.IsValidFieldType(in.FieldType) {
		return nil, errs.NewValidationError("RULE_FIELD_TYPE_INVALID", "unknown field type: "+in.FieldType, nil)
	}
	if err := domain.ValidateFieldOptions(in.FieldType, in.Options); err != nil {
		return nil, err
	}
	result, err := c.repo.RetryUpdateRuleLabelField(ctx, in.ID, func(f *domain.RuleLabelField) error {
		f.Name = in.Name
		f.FieldType = in.FieldType
		f.Options = in.Options
		f.Required = in.Required
		f.SortOrder = in.SortOrder
		f.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToRuleLabelFieldOutput(result), nil
}
