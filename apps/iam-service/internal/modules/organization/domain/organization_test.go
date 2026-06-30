package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewOrganization(t *testing.T) {
	t.Parallel()

	t.Run("return organization with generated ID and input fields", func(t *testing.T) {
		in := CreateOrganizationInput{Code: "ORG001", Name: "Acme", LogoURL: "https://acme.com/logo.png", Address: "123 Main St"}
		org := NewOrganization(in)
		assert.NotEmpty(t, org.ID)
		assert.Equal(t, "ORG001", org.Code)
		assert.Equal(t, "Acme", org.Name)
		assert.Equal(t, "https://acme.com/logo.png", *org.LogoURL)
		assert.Equal(t, "123 Main St", *org.Address)
		assert.False(t, org.Locked)
	})
}

func TestNewOrgRole(t *testing.T) {
	t.Parallel()

	t.Run("return org role with generated ID and input fields", func(t *testing.T) {
		in := CreateOrgRoleInput{Name: "Manager", AppID: "app-ops", Description: "Manages ops"}
		role := NewOrgRole(in)
		assert.NotEmpty(t, role.ID)
		assert.Equal(t, "Manager", role.Name)
		assert.Equal(t, "app-ops", role.AppID)
		assert.Equal(t, "Manages ops", *role.Description)
	})
}

func TestNewOrgMember(t *testing.T) {
	t.Parallel()

	t.Run("return org member with generated ID and input fields", func(t *testing.T) {
		in := CreateOrgMemberInput{OrgID: "org-1", UserID: "user-1", RoleIDs: []string{"role-1"}, JobTitle: "Engineer", IsMainContact: true}
		member := NewOrgMember(in)
		assert.NotEmpty(t, member.ID)
		assert.Equal(t, "org-1", member.OrgID)
		assert.Equal(t, "user-1", member.UserID)
		assert.Equal(t, []string{"role-1"}, member.RoleIDs)
		assert.Equal(t, "Engineer", *member.JobTitle)
		assert.True(t, *member.IsMainContact)
		assert.False(t, member.Disabled)
	})
}

func TestOrgRole_ValidateDelete(t *testing.T) {
	t.Parallel()

	t.Run("return nil", func(t *testing.T) {
		role := &OrgRole{ID: "role-1", Name: "Manager"}
		assert.Nil(t, role.ValidateDelete())
	})
}
