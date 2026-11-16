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
		org.Update(UpdateOrganizationInput{Name: "New", LogoURL: "logo", Address: "addr", Metadata: "{}", Apps: []string{"app-b"}}, "actor-1")
		assert.Equal(t, "New", org.Name)
		assert.Equal(t, "logo", *org.LogoURL)
		assert.Equal(t, "addr", *org.Address)
		assert.Equal(t, "{}", *org.Metadata)
		assert.Equal(t, []string{"app-b"}, org.Apps)
		assert.Equal(t, "actor-1", *org.UpdatedByID)
	})

	t.Run("return organization with apps unchanged when apps nil", func(t *testing.T) {
		org := &Organization{Name: "Old", Apps: []string{"app-a"}}
		org.Update(UpdateOrganizationInput{Name: "New"}, "actor-1")
		assert.Equal(t, []string{"app-a"}, org.Apps)
		assert.Nil(t, org.LogoURL)
	})
}

func TestOrganization_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return organization marked deleted when soft deleted", func(t *testing.T) {
		now := time.Now().UTC()
		org := &Organization{ID: "org-1"}
		org.SoftDelete("actor-1", now)
		assert.Equal(t, now, *org.DeletedAt)
		assert.Equal(t, "actor-1", *org.UpdatedByID)
	})
}

func TestOrgRole_Update(t *testing.T) {
	t.Parallel()

	t.Run("return role with input fields applied when updated", func(t *testing.T) {
		role := &OrgRole{Name: "Old", AppID: "app-ops"}
		role.Update(UpdateOrgRoleInput{RoleID: "role-1", Name: "New", Description: "desc"}, "actor-1")
		assert.Equal(t, "New", role.Name)
		assert.Equal(t, "desc", *role.Description)
		assert.Equal(t, "app-ops", role.AppID)
		assert.Equal(t, "actor-1", *role.UpdatedByID)
	})
}

func TestOrgRole_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return nil and mark deleted when soft deleted", func(t *testing.T) {
		now := time.Now().UTC()
		role := &OrgRole{ID: "role-1"}
		err := role.SoftDelete("actor-1", now)
		assert.NoError(t, err)
		assert.Equal(t, now, *role.DeletedAt)
		assert.Equal(t, "actor-1", *role.UpdatedByID)
	})
}

func TestOrgMember_Update(t *testing.T) {
	t.Parallel()

	t.Run("return member with input fields applied when updated", func(t *testing.T) {
		member := &OrgMember{OrgID: "org-1", RoleIDs: []string{"role-1"}}
		member.Update(UpdateOrgMemberInput{RoleIDs: []string{"role-2"}, JobTitle: "Lead", IsMainContact: true}, "actor-1")
		assert.Equal(t, []string{"role-2"}, member.RoleIDs)
		assert.Equal(t, "Lead", *member.JobTitle)
		assert.True(t, *member.IsMainContact)
		assert.Equal(t, "org-1", member.OrgID)
		assert.Equal(t, "actor-1", *member.UpdatedByID)
	})
}

func TestOrgMember_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return member marked deleted when soft deleted", func(t *testing.T) {
		now := time.Now().UTC()
		member := &OrgMember{ID: "member-1"}
		member.SoftDelete("actor-1", now)
		assert.Equal(t, now, *member.DeletedAt)
		assert.Equal(t, "actor-1", *member.UpdatedByID)
	})
}
