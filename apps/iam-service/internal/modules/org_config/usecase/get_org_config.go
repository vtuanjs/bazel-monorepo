package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetOrgConfig(ctx context.Context, orgID, key string) (*domain.OrgConfig, error) {
	row, err := q.q.GetOrgConfigByKeyName(ctx, q.getDB(ctx), ocdb.GetOrgConfigByKeyNameParams{OrgID: orgID, Name: key})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	result := orgConfigFromKeyNameRow(*row)
	return &result, nil
}
