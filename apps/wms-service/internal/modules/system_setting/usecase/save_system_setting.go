package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/domain"
	systemsettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// SaveSystemSetting stores the org's access token for one carrier: it creates
// the row on first use and replaces the token on every later call. There is
// exactly one live row per (org, carrier), enforced by
// uq_system_settings_org_type.
//
// The legacy handler read the document, then saved it back with `_id` set,
// which loses an update when two cron instances refresh the same token at
// once. Here the create arm maps that collision (unique violation) onto the
// update arm instead, so the loser of the race still writes its token.
func (c *command) SaveSystemSetting(ctx context.Context, in domain.SaveSystemSettingInput) (*domain.SystemSettingOutput, error) {
	if !in.SettingType.Valid() {
		return nil, errs.NewValidationError("SYSTEM_SETTING_INVALID_TYPE", "unknown system setting type", nil)
	}
	if in.AccessToken == "" {
		return nil, errs.NewValidationError("SYSTEM_SETTING_TOKEN_REQUIRED", "access token is required", nil)
	}

	actorID := cserver.UserIDFromCtx(ctx)

	existing, err := c.findByType(ctx, in.OrgID, in.SettingType)
	if err != nil {
		return nil, err
	}

	if existing == nil {
		s := domain.NewSystemSetting(in.OrgID, in, actorID)
		saved, err := c.repo.InsertSystemSetting(ctx, &s)
		if err == nil {
			return domain.ToOutput(saved), nil
		}
		if !errs.IsDuplicateError(err) {
			return nil, err
		}
		// Lost the create race — re-read and fall through to the update arm.
		existing, err = c.findByType(ctx, in.OrgID, in.SettingType)
		if err != nil {
			return nil, err
		}
		if existing == nil {
			return nil, errs.NewConflictError("SYSTEM_SETTING_UPDATE_CONFLICT", "system setting was updated by another transaction, please retry", nil)
		}
	}

	updated, err := c.repo.RetryUpdateSystemSetting(ctx, existing.ID, in.OrgID, func(s *domain.SystemSetting) error {
		s.AccessToken = in.AccessToken
		s.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(updated), nil
}

// findByType returns nil when the org has no row for that carrier yet.
func (c *command) findByType(ctx context.Context, orgID string, settingType domain.Type) (*domain.SystemSetting, error) {
	row, err := c.q.GetSystemSettingByType(ctx, c.getDB(ctx), systemsettingdb.GetSystemSettingByTypeParams{
		OrgID:       orgID,
		SettingType: systemsettingdb.SystemSettingType(settingType),
	})
	if err != nil || row == nil {
		return nil, err
	}
	return &domain.SystemSetting{ID: row.ID, OrgID: row.OrgID, Version: row.Version}, nil
}
