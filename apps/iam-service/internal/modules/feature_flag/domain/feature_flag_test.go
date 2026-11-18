package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFeatureFlag_Update(t *testing.T) {
	t.Parallel()

	t.Run("return flag with input fields when updated", func(t *testing.T) {
		creator := "creator"
		ff := FeatureFlag{ID: "ff-1", Name: "beta", CreatedByID: &creator}
		ff.Update(UpdateFeatureFlagInput{ID: "ff-1", Description: "desc", Enabled: true, Inverse: true, OrgIDs: []string{"o1"}})
		if assert.NotNil(t, ff.Description) {
			assert.Equal(t, "desc", *ff.Description)
		}
		assert.True(t, ff.Enabled)
		assert.True(t, ff.Inverse)
		assert.Nil(t, ff.UpdatedByID)
		assert.Equal(t, "beta", ff.Name)
		assert.Equal(t, &creator, ff.CreatedByID)
	})

	t.Run("return flag with nil description when description is empty", func(t *testing.T) {
		desc := "old"
		ff := FeatureFlag{ID: "ff-1", Description: &desc, Enabled: true, Inverse: true}
		ff.Update(UpdateFeatureFlagInput{ID: "ff-1"})
		assert.Nil(t, ff.Description)
		assert.Nil(t, ff.UpdatedByID)
		assert.False(t, ff.Enabled)
		assert.False(t, ff.Inverse)
	})
}

func TestFeatureFlag_IsLive(t *testing.T) {
	t.Parallel()

	t.Run("return true when enabled and not deleted", func(t *testing.T) {
		ff := FeatureFlag{Enabled: true}
		assert.True(t, ff.IsLive())
	})

	t.Run("return false when deleted", func(t *testing.T) {
		now := time.Now()
		ff := FeatureFlag{Enabled: true, DeletedAt: &now}
		assert.False(t, ff.IsLive())
	})

	t.Run("return false when globally disabled", func(t *testing.T) {
		ff := FeatureFlag{Enabled: false}
		assert.False(t, ff.IsLive())
	})
}

func TestFeatureFlag_EnabledForOrg(t *testing.T) {
	t.Parallel()

	t.Run("return true when allowlist and org is listed", func(t *testing.T) {
		ff := FeatureFlag{Enabled: true}
		assert.True(t, ff.EnabledForOrg(true))
	})

	t.Run("return false when allowlist and org is not listed", func(t *testing.T) {
		ff := FeatureFlag{Enabled: true}
		assert.False(t, ff.EnabledForOrg(false))
	})

	t.Run("return false when denylist and org is listed", func(t *testing.T) {
		ff := FeatureFlag{Enabled: true, Inverse: true}
		assert.False(t, ff.EnabledForOrg(true))
	})

	t.Run("return true when denylist and org is not listed", func(t *testing.T) {
		ff := FeatureFlag{Enabled: true, Inverse: true}
		assert.True(t, ff.EnabledForOrg(false))
	})
}

func TestDiffOrgIDs(t *testing.T) {
	t.Parallel()

	t.Run("return added and removed ids when membership differs", func(t *testing.T) {
		toAdd, toRemove := DiffOrgIDs([]string{"a", "b"}, []string{"b", "c"})
		assert.Equal(t, []string{"c"}, toAdd)
		assert.Equal(t, []string{"a"}, toRemove)
	})

	t.Run("return nil slices when membership already matches", func(t *testing.T) {
		toAdd, toRemove := DiffOrgIDs([]string{"a", "b"}, []string{"b", "a"})
		assert.Nil(t, toAdd)
		assert.Nil(t, toRemove)
	})

	t.Run("return all current ids to remove when desired is empty", func(t *testing.T) {
		toAdd, toRemove := DiffOrgIDs([]string{"a", "b"}, nil)
		assert.Nil(t, toAdd)
		assert.Equal(t, []string{"a", "b"}, toRemove)
	})

	t.Run("return all desired ids to add when current is empty", func(t *testing.T) {
		toAdd, toRemove := DiffOrgIDs(nil, []string{"a", "b"})
		assert.Equal(t, []string{"a", "b"}, toAdd)
		assert.Nil(t, toRemove)
	})
}

func TestFeatureFlag_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := FeatureFlag{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		if assert.NotNil(t, x.UpdatedAt) {
			assert.WithinDuration(t, time.Now(), *x.UpdatedAt, time.Second)
			assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		}
		assert.EqualValues(t, 3, x.Version)
	})
}
