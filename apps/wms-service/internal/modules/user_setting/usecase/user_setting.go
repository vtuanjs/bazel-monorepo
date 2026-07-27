package usecase

import (
	"context"
	"encoding/json"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/domain"
	usersettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

func rowToOutput(row usersettingdb.UserSetting) domain.UserSettingOutput {
	return domain.UserSettingOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		UserID:    row.UserID,
		Setting:   row.Setting,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		Version:   row.Version,
	}
}

func (c *command) SetUserSetting(ctx context.Context, in domain.SetUserSettingInput) (*domain.UserSettingOutput, error) {
	if in.Key == "" {
		return nil, errs.NewValidationError("USER_SETTING_KEY_REQUIRED", "setting key is required", nil)
	}
	// The value is concatenated into the document with `||`, so it must be
	// valid JSON or the statement fails inside Postgres with an opaque error.
	if !json.Valid(in.Data) {
		return nil, errs.NewValidationError("USER_SETTING_INVALID_JSON", "setting data must be valid JSON", nil)
	}

	actorID := cserver.UserIDFromCtx(ctx)
	row, err := c.q.SetUserSettingKey(ctx, c.getDB(ctx), usersettingdb.SetUserSettingKeyParams{
		ID:      idutil.Uuidv7(),
		OrgID:   in.OrgID,
		UserID:  in.UserID,
		Key:     in.Key,
		Data:    in.Data,
		ActorID: &actorID,
	})
	if err != nil {
		return nil, err
	}
	out := rowToOutput(*row)
	return &out, nil
}

// GetUserSetting returns nil (not an error) when the caller has never saved a
// setting — the legacy endpoint returned an empty body in that case, and the
// frontend treats "no settings yet" as normal.
func (q *query) GetUserSetting(ctx context.Context, orgID, userID string) (*domain.UserSettingOutput, error) {
	row, err := q.q.GetUserSetting(ctx, q.getDB(ctx), usersettingdb.GetUserSettingParams{
		OrgID:  orgID,
		UserID: userID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, nil
	}
	out := rowToOutput(*row)
	return &out, nil
}
