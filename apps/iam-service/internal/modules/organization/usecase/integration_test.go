//go:build integration

package usecase

import (
	"fmt"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type OrgSuite struct {
	testutil.DBSuite
	cmd        *command
	qry        *query
	orgID      string // test org for reads, updates, member ops
	emptyOrgID string // org with no members (for ListOrgMembers_Empty test)
	roleID     string // test role
	role2ID    string // second test role (for update member role swap)
	userID     string // test user 1 (for member ops)
	user2ID    string // test user 2 (for member ops)
	user3ID    string // test user 3 (for member ops)
}

func TestOrgSuite(t *testing.T) {
	suite.Run(t, new(OrgSuite))
}

func (s *OrgSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *OrgSuite) SetupTest() {
	s.DBSuite.SetupTest()

	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated) VALUES ('actor-id', 'actor@test.internal', 'placeholder', 'Actor', true)
		 ON CONFLICT (id) DO NOTHING`,
	)
	s.Require().NoError(err)

	// Two test orgs
	s.orgID = "org-integ-test-1"
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO organizations (id, code, name, owner_id, created_by_id) VALUES ($1, 'INTEGTEST1', 'Integ Test Org', 'actor-id', 'actor-id')`,
		s.orgID,
	)
	s.Require().NoError(err)

	s.emptyOrgID = "org-integ-test-2"
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO organizations (id, code, name, owner_id, created_by_id) VALUES ($1, 'INTEGTEST2', 'Integ Test Org 2', 'actor-id', 'actor-id')`,
		s.emptyOrgID,
	)
	s.Require().NoError(err)

	// Two test roles
	s.roleID = "role-integ-test-1"
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO roles (id, name, "group", created_by_id) VALUES ($1, 'Integ Test Role 1', 'ENGINEERING', 'actor-id')`,
		s.roleID,
	)
	s.Require().NoError(err)

	s.role2ID = "role-integ-test-2"
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO roles (id, name, "group", created_by_id) VALUES ($1, 'Integ Test Role 2', 'ENGINEERING', 'actor-id')`,
		s.role2ID,
	)
	s.Require().NoError(err)

	// Three test users for member operations
	s.userID = "user-integ-1"
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated) VALUES ($1, 'user-integ-1@test.internal', 'placeholder', 'User One', true)`,
		s.userID,
	)
	s.Require().NoError(err)

	s.user2ID = "user-integ-2"
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated) VALUES ($1, 'user-integ-2@test.internal', 'placeholder', 'User Two', true)`,
		s.user2ID,
	)
	s.Require().NoError(err)

	s.user3ID = "user-integ-3"
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated) VALUES ($1, 'user-integ-3@test.internal', 'placeholder', 'User Three', true)`,
		s.user3ID,
	)
	s.Require().NoError(err)

	repo := orgrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo)
	s.qry = NewQuery(s.Pool)
}

// ── CreateOrganization ─────────────────────────────────────────────────────

func (s *OrgSuite) TestCreateOrganization_Success() {
	in := domain.CreateOrganizationInput{
		Code:     "TESTORG",
		Name:     "Test Organization",
		LogoURL:  "https://logo.example/test.png",
		Address:  "123 Test St",
		Metadata: `{"tier":"gold"}`,
		// AdminEmail/AdminFirstName/AdminLastName are accepted by the input but
		// CreateOrganization does not provision an admin user/member — it only
		// inserts the organization row with the actor as creator/owner.
		AdminEmail:     "admin@example.com",
		AdminFirstName: "Ad",
		AdminLastName:  "Min",
	}

	out, err := s.cmd.CreateOrganization(s.Ctx, in)

	s.NoError(err)
	s.NotEmpty(out.ID)
	s.Equal(in.Code, out.Code)
	s.Equal(in.Name, out.Name)

	// Verify the row was actually persisted — read columns straight from the
	// table (via s.Tx) rather than through the query usecase under test.
	var (
		code      string
		name      string
		logoURL   *string
		address   *string
		metadata  *[]byte
		locked    bool
		ownerID   *string
		createdBy *string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT code, name, logo_url, address, metadata, locked, owner_id, created_by_id FROM organizations WHERE id = $1`, out.ID,
	).Scan(&code, &name, &logoURL, &address, &metadata, &locked, &ownerID, &createdBy))
	s.Equal("TESTORG", code)
	s.Equal("Test Organization", name)
	s.Require().NotNil(logoURL)
	s.Equal("https://logo.example/test.png", *logoURL)
	s.Require().NotNil(address)
	s.Equal("123 Test St", *address)
	s.Require().NotNil(metadata)
	// metadata is JSONB — Postgres reformats whitespace, so compare semantically.
	s.JSONEq(`{"tier":"gold"}`, string(*metadata))
	s.False(locked)
	s.Require().NotNil(ownerID)
	s.Equal("actor-id", *ownerID)
	s.Require().NotNil(createdBy)
	s.Equal("actor-id", *createdBy)
}

func (s *OrgSuite) TestCreateOrganization_DuplicateCode() {
	// "INTEGTEST1" was inserted in SetupTest — reusing it must trigger a duplicate error.
	_, err := s.cmd.CreateOrganization(s.Ctx, domain.CreateOrganizationInput{Code: "INTEGTEST1", Name: "Clashing Org"})

	s.True(errs.IsDuplicateError(err))
}

// ── UpdateOrganization ─────────────────────────────────────────────────────

func (s *OrgSuite) TestUpdateOrganization_Success() {
	// Insert a test-owned organization to update (explicit ID, version starts at 0).
	const orgID = "org-update-target"
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO organizations (id, code, name, created_by_id) VALUES ($1, 'UPDORG', 'Original Name', 'actor-id')`,
		orgID,
	)
	s.Require().NoError(err)

	in := domain.UpdateOrganizationInput{
		ID:       orgID,
		Name:     "Updated Name",
		LogoURL:  "https://logo.example/updated.png",
		Address:  "456 Updated Ave",
		Metadata: `{"tier":"platinum"}`,
	}

	out, err := s.cmd.UpdateOrganization(s.Ctx, in)

	s.NoError(err)
	s.Equal(orgID, out.ID)
	s.Equal("Updated Name", out.Name)

	// Verify the persisted row reflects the change (read straight from the table).
	var (
		name      string
		logoURL   *string
		address   *string
		updatedBy *string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT name, logo_url, address, updated_by_id FROM organizations WHERE id = $1`, orgID,
	).Scan(&name, &logoURL, &address, &updatedBy))
	s.Equal("Updated Name", name)
	s.Require().NotNil(logoURL)
	s.Equal("https://logo.example/updated.png", *logoURL)
	s.Require().NotNil(address)
	s.Equal("456 Updated Ave", *address)
	s.Require().NotNil(updatedBy)
	s.Equal("actor-id", *updatedBy)
}

func (s *OrgSuite) TestUpdateOrganization_NotFound() {
	_, err := s.cmd.UpdateOrganization(s.Ctx, domain.UpdateOrganizationInput{
		ID:   "nonexistent-org-id",
		Name: "Whatever",
	})

	s.True(errs.IsNotFoundError(err))
}

// ── DeleteOrganization ─────────────────────────────────────────────────────

func (s *OrgSuite) TestDeleteOrganization_Success() {
	const orgID = "org-delete-target"
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO organizations (id, code, name, created_by_id) VALUES ($1, 'DELORG', 'Doomed Org', 'actor-id')`,
		orgID,
	)
	s.Require().NoError(err)

	out, err := s.cmd.DeleteOrganization(s.Ctx, orgID)

	s.NoError(err)
	s.Equal(orgID, out.ID)

	// Soft delete: the row still exists but deleted_at is now set.
	var deletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM organizations WHERE id = $1`, orgID,
	).Scan(&deletedAt))
	s.Require().NotNil(deletedAt)
}

func (s *OrgSuite) TestDeleteOrganization_NotFound() {
	_, err := s.cmd.DeleteOrganization(s.Ctx, "nonexistent-org-id")

	s.True(errs.IsNotFoundError(err))
}

// ── GetOrganization ────────────────────────────────────────────────────────

func (s *OrgSuite) TestGetOrganization_ReturnsCreatedOrg() {
	out, err := s.qry.GetOrganization(s.Ctx, s.orgID)

	s.NoError(err)
	s.Equal(s.orgID, out.ID)
	s.Equal("INTEGTEST1", out.Code)
	s.Equal("Integ Test Org", out.Name)
}

func (s *OrgSuite) TestGetOrganization_NotFound() {
	_, err := s.qry.GetOrganization(s.Ctx, "nonexistent-org-id")

	s.True(errs.IsNotFoundError(err))
}

// ── ListOrganizations ──────────────────────────────────────────────────────

func (s *OrgSuite) TestListOrganizations_ReturnsCreatedOrgs() {
	// SetupTest inserts 2 organizations (s.orgID and s.emptyOrgID).
	items, total, err := s.qry.ListOrganizations(s.Ctx, domain.ListOrganizationsInput{Limit: 100})

	s.NoError(err)
	s.GreaterOrEqual(total, int64(2))
	s.NotEmpty(items)
}

func (s *OrgSuite) TestListOrganizations_DefaultLimitWhenZero() {
	// Limit=0 applies the 50-row default; total counts all live organizations.
	items, total, err := s.qry.ListOrganizations(s.Ctx, domain.ListOrganizationsInput{Limit: 0})

	s.NoError(err)
	s.Greater(total, int64(0))
	s.NotEmpty(items)
}

func (s *OrgSuite) TestListOrganizations_SkipBeyondTotal() {
	items, total, err := s.qry.ListOrganizations(s.Ctx, domain.ListOrganizationsInput{Limit: 50, Offset: 10000})

	s.NoError(err)
	s.Greater(total, int64(0))
	s.Empty(items)
}

// ── CreateOrgRole ──────────────────────────────────────────────────────────

func (s *OrgSuite) TestCreateOrgRole_Success() {
	in := domain.CreateOrgRoleInput{
		Name:        "Integ Org Role",
		Group:       "ENGINEERING",
		Description: "an org role created in the integration test",
	}

	out, err := s.cmd.CreateOrgRole(s.Ctx, in)

	s.NoError(err)
	s.NotEmpty(out.ID)
	s.Equal(in.Name, out.Name)
	s.Equal(in.Group, out.Group)

	// Org roles persist into the shared roles table — verify the row directly.
	var (
		name      string
		group     string
		desc      *string
		createdBy *string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT name, "group", description, created_by_id FROM roles WHERE id = $1`, out.ID,
	).Scan(&name, &group, &desc, &createdBy))
	s.Equal("Integ Org Role", name)
	s.Equal("ENGINEERING", group)
	s.Require().NotNil(desc)
	s.Equal("an org role created in the integration test", *desc)
	s.Require().NotNil(createdBy)
	s.Equal("actor-id", *createdBy)
}

func (s *OrgSuite) TestCreateOrgRole_DuplicateName() {
	// "Integ Test Role 1" was inserted in SetupTest — reusing the name must trigger a duplicate error.
	_, err := s.cmd.CreateOrgRole(s.Ctx, domain.CreateOrgRoleInput{Name: "Integ Test Role 1", Group: "ENGINEERING"})

	s.True(errs.IsDuplicateError(err))
}

// ── UpdateOrgRole ──────────────────────────────────────────────────────────

func (s *OrgSuite) TestUpdateOrgRole_Success() {
	// Insert a test-owned role to update.
	const roleID = "role-update-target"
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO roles (id, name, "group", description, created_by_id) VALUES ($1, 'Integ Role Original', 'ENGINEERING', 'before', 'actor-id')`,
		roleID,
	)
	s.Require().NoError(err)

	in := domain.UpdateOrgRoleInput{
		RoleID:      roleID,
		Name:        "Integ Role Updated",
		Description: "after",
	}

	out, err := s.cmd.UpdateOrgRole(s.Ctx, in)

	s.NoError(err)
	s.Equal(roleID, out.ID)
	s.Equal("Integ Role Updated", out.Name)

	var (
		name      string
		desc      *string
		updatedBy *string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT name, description, updated_by_id FROM roles WHERE id = $1`, roleID,
	).Scan(&name, &desc, &updatedBy))
	s.Equal("Integ Role Updated", name)
	s.Require().NotNil(desc)
	s.Equal("after", *desc)
	s.Require().NotNil(updatedBy)
	s.Equal("actor-id", *updatedBy)
}

func (s *OrgSuite) TestUpdateOrgRole_NotFound() {
	_, err := s.cmd.UpdateOrgRole(s.Ctx, domain.UpdateOrgRoleInput{
		RoleID: "nonexistent-role-id",
		Name:   "Whatever",
	})

	s.True(errs.IsNotFoundError(err))
}

// ── DeleteOrgRole ──────────────────────────────────────────────────────────

func (s *OrgSuite) TestDeleteOrgRole_Success() {
	const roleID = "role-delete-target"
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO roles (id, name, "group", created_by_id) VALUES ($1, 'Integ Role Doomed', 'ENGINEERING', 'actor-id')`,
		roleID,
	)
	s.Require().NoError(err)

	// orgID is ignored by DeleteOrgRole; only roleID is used.
	out, err := s.cmd.DeleteOrgRole(s.Ctx, s.orgID, roleID)

	s.NoError(err)
	s.Equal(roleID, out.ID)

	var deletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM roles WHERE id = $1`, roleID,
	).Scan(&deletedAt))
	s.Require().NotNil(deletedAt)
}

func (s *OrgSuite) TestDeleteOrgRole_NotFound() {
	_, err := s.cmd.DeleteOrgRole(s.Ctx, s.orgID, "nonexistent-role-id")

	s.True(errs.IsNotFoundError(err))
}

// ── GetOrgRole ─────────────────────────────────────────────────────────────

func (s *OrgSuite) TestGetOrgRole_ReturnsCreatedRole() {
	// orgID is ignored by GetOrgRole; only roleID is used.
	out, err := s.qry.GetOrgRole(s.Ctx, s.orgID, s.roleID)

	s.NoError(err)
	s.Equal(s.roleID, out.ID)
	s.Equal("Integ Test Role 1", out.Name)
	s.Equal("ENGINEERING", out.Group)
}

func (s *OrgSuite) TestGetOrgRole_NotFound() {
	_, err := s.qry.GetOrgRole(s.Ctx, s.orgID, "nonexistent-role-id")

	s.True(errs.IsNotFoundError(err))
}

// ── ListOrgRoles ───────────────────────────────────────────────────────────

func (s *OrgSuite) TestListOrgRoles_ReturnsCreatedRoles() {
	// SetupTest inserts 2 roles (s.roleID and s.role2ID).
	items, total, err := s.qry.ListOrgRoles(s.Ctx, domain.ListOrgRolesInput{Limit: 100})

	s.NoError(err)
	s.GreaterOrEqual(total, int64(2))
	s.NotEmpty(items)
}

func (s *OrgSuite) TestListOrgRoles_SkipBeyondTotal() {
	items, total, err := s.qry.ListOrgRoles(s.Ctx, domain.ListOrgRolesInput{Limit: 50, Offset: 10000})

	s.NoError(err)
	s.Greater(total, int64(0))
	s.Empty(items)
}

// ── CreateOrgMember ────────────────────────────────────────────────────────

func (s *OrgSuite) TestCreateOrgMember_Success() {
	in := domain.CreateOrgMemberInput{
		OrgID:         s.orgID,
		UserID:        s.userID,
		RoleIDs:       []string{s.roleID},
		JobTitle:      "Integration Engineer",
		IsMainContact: true,
	}

	out, err := s.cmd.CreateOrgMember(s.Ctx, in)

	s.NoError(err)
	s.NotEmpty(out.ID)
	s.Equal(s.orgID, out.OrgID)
	s.Equal(s.userID, out.UserID)
	s.Equal([]string{s.roleID}, out.RoleIDs)

	// Verify the persisted membership row.
	var (
		orgID         string
		userID        string
		jobTitle      *string
		isMainContact *bool
		disabled      bool
		createdBy     *string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT org_id, user_id, job_title, is_main_contact, disabled, created_by_id FROM org_members WHERE id = $1`, out.ID,
	).Scan(&orgID, &userID, &jobTitle, &isMainContact, &disabled, &createdBy))
	s.Equal(s.orgID, orgID)
	s.Equal(s.userID, userID)
	s.Require().NotNil(jobTitle)
	s.Equal("Integration Engineer", *jobTitle)
	s.Require().NotNil(isMainContact)
	s.True(*isMainContact)
	s.False(disabled)
	s.Require().NotNil(createdBy)
	s.Equal("actor-id", *createdBy)

	// Verify the role assignment landed in the junction table.
	var roleID string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT role_id FROM org_member_roles WHERE org_member_id = $1 AND deleted_at IS NULL`, out.ID,
	).Scan(&roleID))
	s.Equal(s.roleID, roleID)
}

func (s *OrgSuite) TestCreateOrgMember_DuplicateUserInOrg() {
	// Add s.userID to s.orgID first, then try adding the same user again.
	_, err := s.cmd.CreateOrgMember(s.Ctx, domain.CreateOrgMemberInput{
		OrgID:   s.orgID,
		UserID:  s.userID,
		RoleIDs: []string{s.roleID},
	})
	s.Require().NoError(err)

	_, err = s.cmd.CreateOrgMember(s.Ctx, domain.CreateOrgMemberInput{
		OrgID:   s.orgID,
		UserID:  s.userID,
		RoleIDs: []string{s.roleID},
	})
	s.True(errs.IsDuplicateError(err))
}

// ── UpdateOrgMember ────────────────────────────────────────────────────────

func (s *OrgSuite) TestUpdateOrgMember_Success() {
	// Insert a test-owned membership to update (use s.user2ID to avoid conflicts with other tests).
	const memberID = "member-update-target"
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO org_members (id, org_id, user_id, disabled, job_title, is_main_contact, created_by_id)
		 VALUES ($1, $2, $3, false, 'Junior', false, 'actor-id')`,
		memberID, s.orgID, s.user2ID,
	)
	s.Require().NoError(err)
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO org_member_roles (id, org_member_id, role_id, created_by_id)
		 VALUES ('omr-update-target', $1, $2, 'actor-id')`,
		memberID, s.roleID,
	)
	s.Require().NoError(err)

	in := domain.UpdateOrgMemberInput{
		OrgID:         s.orgID,
		MemberID:      memberID,
		RoleIDs:       []string{s.role2ID},
		JobTitle:      "Senior",
		IsMainContact: true,
	}

	out, err := s.cmd.UpdateOrgMember(s.Ctx, in)

	s.NoError(err)
	s.Equal(memberID, out.ID)
	s.Equal([]string{s.role2ID}, out.RoleIDs)

	var (
		jobTitle      *string
		isMainContact *bool
		updatedBy     *string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT job_title, is_main_contact, updated_by_id FROM org_members WHERE id = $1`, memberID,
	).Scan(&jobTitle, &isMainContact, &updatedBy))
	s.Require().NotNil(jobTitle)
	s.Equal("Senior", *jobTitle)
	s.Require().NotNil(isMainContact)
	s.True(*isMainContact)
	s.Require().NotNil(updatedBy)
	s.Equal("actor-id", *updatedBy)

	// The junction now reflects exactly the new role set: role2ID active,
	// roleID soft-deleted.
	var activeRole string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT role_id FROM org_member_roles WHERE org_member_id = $1 AND deleted_at IS NULL`, memberID,
	).Scan(&activeRole))
	s.Equal(s.role2ID, activeRole)

	var role1DeletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM org_member_roles WHERE org_member_id = $1 AND role_id = $2`, memberID, s.roleID,
	).Scan(&role1DeletedAt))
	s.Require().NotNil(role1DeletedAt)
}

func (s *OrgSuite) TestUpdateOrgMember_NotFound() {
	_, err := s.cmd.UpdateOrgMember(s.Ctx, domain.UpdateOrgMemberInput{
		OrgID:    s.orgID,
		MemberID: "nonexistent-member-id",
		RoleIDs:  []string{s.roleID},
	})

	s.True(errs.IsNotFoundError(err))
}

// ── DeleteOrgMember ────────────────────────────────────────────────────────

func (s *OrgSuite) TestDeleteOrgMember_Success() {
	const memberID = "member-delete-target"
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO org_members (id, org_id, user_id, disabled, created_by_id)
		 VALUES ($1, $2, $3, false, 'actor-id')`,
		memberID, s.orgID, s.user3ID,
	)
	s.Require().NoError(err)

	// orgID is ignored by DeleteOrgMember; only memberID is used.
	out, err := s.cmd.DeleteOrgMember(s.Ctx, s.orgID, memberID)

	s.NoError(err)
	s.Equal(memberID, out.ID)

	var deletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM org_members WHERE id = $1`, memberID,
	).Scan(&deletedAt))
	s.Require().NotNil(deletedAt)
}

func (s *OrgSuite) TestDeleteOrgMember_NotFound() {
	_, err := s.cmd.DeleteOrgMember(s.Ctx, s.orgID, "nonexistent-member-id")

	s.True(errs.IsNotFoundError(err))
}

// ── GetOrgMember ───────────────────────────────────────────────────────────

func (s *OrgSuite) TestGetOrgMember_ReturnsCreatedMember() {
	const memberID = "member-read-target"
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO org_members (id, org_id, user_id, disabled, created_by_id)
		 VALUES ($1, $2, $3, false, 'actor-id')`,
		memberID, s.orgID, s.userID,
	)
	s.Require().NoError(err)

	out, err := s.qry.GetOrgMember(s.Ctx, s.orgID, memberID)

	s.NoError(err)
	s.Equal(memberID, out.ID)
	s.Equal(s.orgID, out.OrgID)
	s.Equal(s.userID, out.UserID)
}

func (s *OrgSuite) TestGetOrgMember_NotFound() {
	_, err := s.qry.GetOrgMember(s.Ctx, s.orgID, "nonexistent-member-id")

	s.True(errs.IsNotFoundError(err))
}

// ── ListOrgMembers ─────────────────────────────────────────────────────────

func (s *OrgSuite) TestListOrgMembers_ReturnsCreatedMembers() {
	// Create 2 members inline for s.orgID.
	for i, uid := range []string{s.userID, s.user2ID} {
		_, err := s.Tx.Exec(s.Ctx,
			`INSERT INTO org_members (id, org_id, user_id, disabled, created_by_id)
			 VALUES ($1, $2, $3, false, 'actor-id')`,
			fmt.Sprintf("member-list-%d", i+1), s.orgID, uid,
		)
		s.Require().NoError(err)
	}

	items, total, err := s.qry.ListOrgMembers(s.Ctx, domain.ListOrgMembersInput{OrgID: s.orgID, Limit: 100})

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(items, 2)
}

func (s *OrgSuite) TestListOrgMembers_EmptyForOrgWithoutMembers() {
	// s.emptyOrgID was created in SetupTest with no members.
	items, total, err := s.qry.ListOrgMembers(s.Ctx, domain.ListOrgMembersInput{OrgID: s.emptyOrgID, Limit: 100})

	s.NoError(err)
	s.Equal(int64(0), total)
	s.Empty(items)
}
