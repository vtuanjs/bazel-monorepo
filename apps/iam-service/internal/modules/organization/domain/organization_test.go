package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewOrganization(t *testing.T) {
	t.Parallel()

	t.Run("return organization with generated ID and input fields", func(t *testing.T) {
		in := CreateOrganizationInput{Code: "ORG001", Name: "Acme", LogoURL: "https://acme.com/logo.png", Address: "123 Main St"}
		org := NewOrganization(in, "actor-1")
		assert.NotEmpty(t, org.ID)
		assert.Equal(t, "ORG001", org.Code)
		assert.Equal(t, "Acme", org.Name)
		assert.Equal(t, "https://acme.com/logo.png", *org.LogoURL)
		assert.Equal(t, "123 Main St", *org.Address)
		assert.False(t, org.Locked)
		assert.Equal(t, "actor-1", *org.CreatedByID)
		assert.Equal(t, "actor-1", *org.OwnerID)
	})
}

func TestNewOrgRole(t *testing.T) {
	t.Parallel()

	t.Run("return org role with generated ID and input fields", func(t *testing.T) {
		in := CreateOrgRoleInput{Name: "Manager", AppID: "app-ops", Description: "Manages ops"}
		role := NewOrgRole(in, "actor-1")
		assert.NotEmpty(t, role.ID)
		assert.Equal(t, "Manager", role.Name)
		assert.Equal(t, "app-ops", role.AppID)
		assert.Equal(t, "Manages ops", *role.Description)
		assert.Equal(t, "actor-1", *role.CreatedByID)
	})
}

func TestNewOrgMember(t *testing.T) {
	t.Parallel()

	t.Run("return org member with generated ID and input fields", func(t *testing.T) {
		in := CreateOrgMemberInput{OrgID: "org-1", UserID: "user-1", RoleIDs: []string{"role-1"}, JobTitle: "Engineer", IsMainContact: true}
		member := NewOrgMember(in, "actor-1")
		assert.NotEmpty(t, member.ID)
		assert.Equal(t, "org-1", member.OrgID)
		assert.Equal(t, "user-1", member.UserID)
		assert.Equal(t, []string{"role-1"}, member.RoleIDs)
		assert.Equal(t, "Engineer", *member.JobTitle)
		assert.True(t, *member.IsMainContact)
		assert.False(t, member.Disabled)
		assert.Equal(t, "actor-1", *member.CreatedByID)
	})
}

func TestOrgRole_ValidateDelete(t *testing.T) {
	t.Parallel()

	t.Run("return nil", func(t *testing.T) {
		role := &OrgRole{ID: "role-1", Name: "Manager"}
		assert.Nil(t, role.ValidateDelete())
	})
}

func TestOrganization_Update(t *testing.T) {
	t.Parallel()

	t.Run("return organization with input fields applied when apps given", func(t *testing.T) {
		org := &Organization{Name: "Old", Apps: []string{"app-a"}}
		org.Update(UpdateOrganizationInput{Name: "New", LogoURL: "logo", Address: "addr", Metadata: "{}", Apps: []string{"app-b"}})
		assert.Equal(t, "New", org.Name)
		assert.Equal(t, "logo", *org.LogoURL)
		assert.Equal(t, "addr", *org.Address)
		assert.Equal(t, "{}", *org.Metadata)
		assert.Equal(t, []string{"app-b"}, org.Apps)
		assert.Nil(t, org.UpdatedByID)
	})

	t.Run("return organization with apps unchanged when apps nil", func(t *testing.T) {
		org := &Organization{Name: "Old", Apps: []string{"app-a"}}
		org.Update(UpdateOrganizationInput{Name: "New"})
		assert.Equal(t, []string{"app-a"}, org.Apps)
		assert.Nil(t, org.LogoURL)
	})
}

func TestOrganization_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return organization marked deleted when soft deleted", func(t *testing.T) {
		org := &Organization{ID: "org-1"}
		org.SoftDelete()
		assert.WithinDuration(t, time.Now(), *org.DeletedAt, time.Second)
		assert.Nil(t, org.UpdatedByID)
	})
}

func TestOrgRole_Update(t *testing.T) {
	t.Parallel()

	t.Run("return role with input fields applied when updated", func(t *testing.T) {
		role := &OrgRole{Name: "Old", AppID: "app-ops"}
		role.Update(UpdateOrgRoleInput{RoleID: "role-1", Name: "New", Description: "desc"})
		assert.Equal(t, "New", role.Name)
		assert.Equal(t, "desc", *role.Description)
		assert.Equal(t, "app-ops", role.AppID)
		assert.Nil(t, role.UpdatedByID)
	})
}

func TestOrgRole_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return nil and mark deleted when soft deleted", func(t *testing.T) {
		role := &OrgRole{ID: "role-1"}
		err := role.SoftDelete()
		assert.NoError(t, err)
		assert.WithinDuration(t, time.Now(), *role.DeletedAt, time.Second)
		assert.Nil(t, role.UpdatedByID)
	})
}

func TestOrgMember_Update(t *testing.T) {
	t.Parallel()

	t.Run("return member with input fields applied when updated", func(t *testing.T) {
		member := &OrgMember{OrgID: "org-1", RoleIDs: []string{"role-1"}}
		member.Update(UpdateOrgMemberInput{RoleIDs: []string{"role-2"}, JobTitle: "Lead", IsMainContact: true})
		assert.Equal(t, []string{"role-2"}, member.RoleIDs)
		assert.Equal(t, "Lead", *member.JobTitle)
		assert.True(t, *member.IsMainContact)
		assert.Equal(t, "org-1", member.OrgID)
		assert.Nil(t, member.UpdatedByID)
	})
}

func TestOrgMember_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return member marked deleted when soft deleted", func(t *testing.T) {
		member := &OrgMember{ID: "member-1"}
		member.SoftDelete()
		assert.WithinDuration(t, time.Now(), *member.DeletedAt, time.Second)
		assert.Nil(t, member.UpdatedByID)
	})
}

func TestOrganization_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := Organization{Version: 3}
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

func TestOrgRole_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := OrgRole{Version: 3}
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

func TestOrgMember_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := OrgMember{Version: 3}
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
