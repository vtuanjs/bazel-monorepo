package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

func (c *command) DeleteOrgConfig(ctx context.Context, orgID, key string) (*domain.OrgConfig, error) {
	row, err := c.q.GetOrgConfigByKeyName(ctx, c.getDB(ctx), ocdb.GetOrgConfigByKeyNameParams{OrgID: orgID, Name: key})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	keyName := row.KeyName
	return c.repo.RetryUpdateOrgConfig(ctx, row.ID, func(c *domain.OrgConfig) error {
		now := time.Now().UTC()
		c.DeletedAt = &now
		c.UpdatedByID = val.PtrStr(cserver.UserIDFromCtx(ctx))
		c.KeyName = keyName
		return nil
	})
}
