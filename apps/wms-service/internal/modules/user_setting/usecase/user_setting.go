package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/domain"
	usersettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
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

func (c *Command) SetUserSetting(ctx context.Context, in domain.SetUserSettingInput) (*domain.UserSettingOutput, error) {
	if err := in.Validate(); err != nil {
		return nil, err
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
func (q *Query) GetUserSetting(ctx context.Context, orgID, userID string) (*domain.UserSettingOutput, error) {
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
