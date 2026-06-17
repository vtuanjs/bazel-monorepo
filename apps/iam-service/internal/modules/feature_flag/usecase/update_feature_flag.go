package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// UpdateFeatureFlag updates the flag's scalar fields and reconciles its org
// list to match input.OrgIDs, both inside one transaction so they commit
// atomically (and retry together on an optimistic-lock conflict).
func (c *command) UpdateFeatureFlag(ctx context.Context, input domain.UpdateFeatureFlagInput) (*domain.FeatureFlag, error) {
	var result *domain.FeatureFlag
	err := transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		actorID := cserver.UserIDFromCtx(txCtx)

		ff, err := c.repo.RetryUpdateFeatureFlag(txCtx, input.ID, func(ff *domain.FeatureFlag) error {
			ff.Description = val.PtrStr(input.Description)
			ff.Enabled = input.Enabled
			ff.Inverse = input.Inverse
			ff.UpdatedByID = val.PtrStr(actorID)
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
func (c *command) syncOrgs(ctx context.Context, featureFlagID string, desired []string, actorID string) error {
	current, err := c.repo.ListOrgIDs(ctx, featureFlagID)
	if err != nil {
		return err
	}

	toAdd, toRemove := diffOrgIDs(current, desired)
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

// diffOrgIDs returns the org IDs to add (in desired but not current) and to
// remove (in current but not desired).
func diffOrgIDs(current, desired []string) (toAdd, toRemove []string) {
	currentSet := make(map[string]struct{}, len(current))
	for _, id := range current {
		currentSet[id] = struct{}{}
	}
	desiredSet := make(map[string]struct{}, len(desired))
	for _, id := range desired {
		desiredSet[id] = struct{}{}
		if _, ok := currentSet[id]; !ok {
			toAdd = append(toAdd, id)
		}
	}
	for _, id := range current {
		if _, ok := desiredSet[id]; !ok {
			toRemove = append(toRemove, id)
		}
	}
	return toAdd, toRemove
}
