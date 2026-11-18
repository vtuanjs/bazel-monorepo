package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// UpdateFeatureFlag updates the flag's scalar fields and reconciles its org
// list to match input.OrgIDs, both inside one transaction so they commit
// atomically (and retry together on an optimistic-lock conflict).
func (c *Command) UpdateFeatureFlag(ctx context.Context, input domain.UpdateFeatureFlagInput) (*domain.FeatureFlag, error) {
	var result *domain.FeatureFlag
	err := transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		actorID := cserver.UserIDFromCtx(txCtx)

		ff, err := c.repo.RetryUpdateFeatureFlag(txCtx, input.ID, func(ff *domain.FeatureFlag) error {
			ff.Update(input)
			ff.MarkUpdated(actorID)
			return nil
		})
		if err != nil {
			return err
		}

		if err := c.syncOrgs(txCtx, input.ID, input.OrgIDs, actorID); err != nil {
			return err
		}

		result = ff
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// syncOrgs reconciles the flag's org membership to exactly `desired`: it adds
// orgs that are missing and removes orgs that are no longer requested.
func (c *Command) syncOrgs(ctx context.Context, featureFlagID string, desired []string, actorID string) error {
	current, err := c.repo.ListOrgIDs(ctx, featureFlagID)
	if err != nil {
		return err
	}

	toAdd, toRemove := domain.DiffOrgIDs(current, desired)
	return transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		if len(toAdd) > 0 {
			if err := c.repo.AddOrgs(txCtx, featureFlagID, toAdd, actorID); err != nil {
				return err
			}
		}
		if len(toRemove) > 0 {
			if err := c.repo.RemoveOrgs(txCtx, featureFlagID, toRemove); err != nil {
				return err
			}
		}
		return nil
	})
}

func (c *Command) AddFeatureFlagOrgs(ctx context.Context, featureFlagID string, orgIDs []string) (*domain.FeatureFlag, error) {
	createdByID := cserver.UserIDFromCtx(ctx)
	if err := c.repo.AddOrgs(ctx, featureFlagID, orgIDs, createdByID); err != nil {
		return nil, err
	}
	return c.repo.GetFeatureFlagByID(ctx, featureFlagID)
}

func (c *Command) RemoveFeatureFlagOrgs(ctx context.Context, featureFlagID string, orgIDs []string) (*domain.FeatureFlag, error) {
	if err := c.repo.RemoveOrgs(ctx, featureFlagID, orgIDs); err != nil {
		return nil, err
	}
	return c.repo.GetFeatureFlagByID(ctx, featureFlagID)
}
