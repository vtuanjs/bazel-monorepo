//go:build integration

package usecase

import (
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
	cmd *command
	qry *query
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

	// Write paths set created_by_id/updated_by_id (FK → users), so the actor
	// must exist. Insert it inline (committed seed users use different IDs).
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated) VALUES ('actor-id', 'actor@test.internal', 'placeholder', 'Actor', true)
		 ON CONFLICT (id) DO NOTHING`,
	)
	s.Require().NoError(err)

	repo := orgrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo)
	s.qry = NewQuery(s.Pool)
}

// userIDByEmail reads a seed user's ID through s.Tx so it observes the same
// (committed) seed rows visible inside the per-test transaction.
func (s *OrgSuite) userIDByEmail(email string) string {
	var id string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT id FROM users WHERE email = $1`, email).Scan(&id))
	return id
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
	// Seed organization org-alpha already owns code "ALPHA".
	_, err := s.cmd.CreateOrganization(s.Ctx, domain.CreateOrganizationInput{Code: "ALPHA", Name: "Clashing Org"})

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

func (s *OrgSuite) TestGetOrganization_ReturnsSeedOrg() {
	// Seed organization org-alpha (code ALPHA, name "Alpha Corporation").
	out, err := s.qry.GetOrganization(s.Ctx, "org-alpha")

	s.NoError(err)
	s.Equal("org-alpha", out.ID)
	s.Equal("ALPHA", out.Code)
	s.Equal("Alpha Corporation", out.Name)
}

func (s *OrgSuite) TestGetOrganization_NotFound() {
	_, err := s.qry.GetOrganization(s.Ctx, "nonexistent-org-id")

	s.True(errs.IsNotFoundError(err))
}

// ── ListOrganizations ──────────────────────────────────────────────────────

func (s *OrgSuite) TestListOrganizations_ReturnsSeedOrgs() {
	// Seed provides 10 organizations (org-alpha..org-kappa).
	items, total, err := s.qry.ListOrganizations(s.Ctx, domain.ListOrganizationsInput{Limit: 100})

	s.NoError(err)
	s.GreaterOrEqual(total, int64(10))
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
	items, total, err := s.qry.ListOrganizations(s.Ctx, domain.ListOrganizationsInput{Limit: 50, Skip: 10000})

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
	// Seed role "Developer" already exists (roles.name is unique).
	_, err := s.cmd.CreateOrgRole(s.Ctx, domain.CreateOrgRoleInput{Name: "Developer", Group: "ENGINEERING"})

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
	out, err := s.cmd.DeleteOrgRole(s.Ctx, "org-alpha", roleID)

	s.NoError(err)
	s.Equal(roleID, out.ID)

	var deletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM roles WHERE id = $1`, roleID,
	).Scan(&deletedAt))
	s.Require().NotNil(deletedAt)
}

func (s *OrgSuite) TestDeleteOrgRole_NotFound() {
	_, err := s.cmd.DeleteOrgRole(s.Ctx, "org-alpha", "nonexistent-role-id")

	s.True(errs.IsNotFoundError(err))
}

// ── GetOrgRole ─────────────────────────────────────────────────────────────

func (s *OrgSuite) TestGetOrgRole_ReturnsSeedRole() {
	// Seed role role-developer (name "Developer", group "ENGINEERING").
	// orgID is ignored; only roleID is used.
	out, err := s.qry.GetOrgRole(s.Ctx, "org-alpha", "role-developer")

	s.NoError(err)
	s.Equal("role-developer", out.ID)
	s.Equal("Developer", out.Name)
	s.Equal("ENGINEERING", out.Group)
}

func (s *OrgSuite) TestGetOrgRole_NotFound() {
	_, err := s.qry.GetOrgRole(s.Ctx, "org-alpha", "nonexistent-role-id")

	s.True(errs.IsNotFoundError(err))
}

// ── ListOrgRoles ───────────────────────────────────────────────────────────

func (s *OrgSuite) TestListOrgRoles_ReturnsSeedRoles() {
	// Seed provides 10 roles (role-org-admin..role-data-analyst).
	items, total, err := s.qry.ListOrgRoles(s.Ctx, domain.ListOrgRolesInput{Limit: 100})

	s.NoError(err)
	s.GreaterOrEqual(total, int64(10))
	s.NotEmpty(items)
}

func (s *OrgSuite) TestListOrgRoles_SkipBeyondTotal() {
	items, total, err := s.qry.ListOrgRoles(s.Ctx, domain.ListOrgRolesInput{Limit: 50, Skip: 10000})

	s.NoError(err)
	s.Greater(total, int64(0))
	s.Empty(items)
}

// ── CreateOrgMember ────────────────────────────────────────────────────────

func (s *OrgSuite) TestCreateOrgMember_Success() {
	// org-kappa has no seed members; charlie is a seed user; role-developer is a seed role.
	charlieID := s.userIDByEmail("charlie@vtuan.js")

	in := domain.CreateOrgMemberInput{
		OrgID:         "org-kappa",
		UserID:        charlieID,
		RoleIDs:       []string{"role-developer"},
		JobTitle:      "Integration Engineer",
		IsMainContact: true,
	}

	out, err := s.cmd.CreateOrgMember(s.Ctx, in)

	s.NoError(err)
	s.NotEmpty(out.ID)
	s.Equal("org-kappa", out.OrgID)
	s.Equal(charlieID, out.UserID)
	s.Equal([]string{"role-developer"}, out.RoleIDs)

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
	s.Equal("org-kappa", orgID)
	s.Equal(charlieID, userID)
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
	s.Equal("role-developer", roleID)
}

func (s *OrgSuite) TestCreateOrgMember_DuplicateUserInOrg() {
	// Seed: alice@vtuan.js is already a member of org-alpha
	// (org_members has a unique (user_id, org_id) constraint).
	aliceID := s.userIDByEmail("alice@vtuan.js")

	_, err := s.cmd.CreateOrgMember(s.Ctx, domain.CreateOrgMemberInput{
		OrgID:   "org-alpha",
		UserID:  aliceID,
		RoleIDs: []string{"role-developer"},
	})

	s.True(errs.IsDuplicateError(err))
}

// ── UpdateOrgMember ────────────────────────────────────────────────────────

func (s *OrgSuite) TestUpdateOrgMember_Success() {
	// Insert a test-owned membership to update.
	const memberID = "member-update-target"
	frankID := s.userIDByEmail("frank@vtuan.js")
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO org_members (id, org_id, user_id, disabled, job_title, is_main_contact, created_by_id)
		 VALUES ($1, 'org-kappa', $2, false, 'Junior', false, 'actor-id')`,
		memberID, frankID,
	)
	s.Require().NoError(err)
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO org_member_roles (id, org_member_id, role_id, created_by_id)
		 VALUES ('omr-update-target', $1, 'role-developer', 'actor-id')`,
		memberID,
	)
	s.Require().NoError(err)

	in := domain.UpdateOrgMemberInput{
		OrgID:         "org-kappa",
		MemberID:      memberID,
		RoleIDs:       []string{"role-manager"},
		JobTitle:      "Senior",
		IsMainContact: true,
	}

	out, err := s.cmd.UpdateOrgMember(s.Ctx, in)

	s.NoError(err)
	s.Equal(memberID, out.ID)
	s.Equal([]string{"role-manager"}, out.RoleIDs)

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

	// The junction now reflects exactly the new role set: role-manager active,
	// role-developer soft-deleted.
	var activeRole string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT role_id FROM org_member_roles WHERE org_member_id = $1 AND deleted_at IS NULL`, memberID,
	).Scan(&activeRole))
	s.Equal("role-manager", activeRole)

	var developerDeletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM org_member_roles WHERE org_member_id = $1 AND role_id = 'role-developer'`, memberID,
	).Scan(&developerDeletedAt))
	s.Require().NotNil(developerDeletedAt)
}

func (s *OrgSuite) TestUpdateOrgMember_NotFound() {
	_, err := s.cmd.UpdateOrgMember(s.Ctx, domain.UpdateOrgMemberInput{
		OrgID:    "org-kappa",
		MemberID: "nonexistent-member-id",
		RoleIDs:  []string{"role-developer"},
	})

	s.True(errs.IsNotFoundError(err))
}

// ── DeleteOrgMember ────────────────────────────────────────────────────────

func (s *OrgSuite) TestDeleteOrgMember_Success() {
	const memberID = "member-delete-target"
	eveID := s.userIDByEmail("eve@vtuan.js")
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO org_members (id, org_id, user_id, disabled, created_by_id)
		 VALUES ($1, 'org-kappa', $2, false, 'actor-id')`,
		memberID, eveID,
	)
	s.Require().NoError(err)

	// orgID is ignored by DeleteOrgMember; only memberID is used.
	out, err := s.cmd.DeleteOrgMember(s.Ctx, "org-kappa", memberID)

	s.NoError(err)
	s.Equal(memberID, out.ID)

	var deletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM org_members WHERE id = $1`, memberID,
	).Scan(&deletedAt))
	s.Require().NotNil(deletedAt)
}

func (s *OrgSuite) TestDeleteOrgMember_NotFound() {
	_, err := s.cmd.DeleteOrgMember(s.Ctx, "org-kappa", "nonexistent-member-id")

	s.True(errs.IsNotFoundError(err))
}

// ── GetOrgMember ───────────────────────────────────────────────────────────

func (s *OrgSuite) TestGetOrgMember_ReturnsSeedMember() {
	// Seed: alice@vtuan.js is a developer in org-alpha. GetOrgMember matches on
	// both member id and org id, so load the seed membership's id first.
	aliceID := s.userIDByEmail("alice@vtuan.js")
	var memberID string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT id FROM org_members WHERE org_id = 'org-alpha' AND user_id = $1`, aliceID,
	).Scan(&memberID))

	out, err := s.qry.GetOrgMember(s.Ctx, "org-alpha", memberID)

	s.NoError(err)
	s.Equal(memberID, out.ID)
	s.Equal("org-alpha", out.OrgID)
	s.Equal(aliceID, out.UserID)
}

func (s *OrgSuite) TestGetOrgMember_NotFound() {
	_, err := s.qry.GetOrgMember(s.Ctx, "org-alpha", "nonexistent-member-id")

	s.True(errs.IsNotFoundError(err))
}

// ── ListOrgMembers ─────────────────────────────────────────────────────────

func (s *OrgSuite) TestListOrgMembers_ReturnsSeedMembers() {
	// Seed: org-alpha has 3 members (internal.admin, alice, bob).
	items, total, err := s.qry.ListOrgMembers(s.Ctx, domain.ListOrgMembersInput{OrgID: "org-alpha", Limit: 100})

	s.NoError(err)
	s.GreaterOrEqual(total, int64(3))
	s.NotEmpty(items)
}

func (s *OrgSuite) TestListOrgMembers_EmptyForOrgWithoutMembers() {
	// org-kappa has no seed members.
	items, total, err := s.qry.ListOrgMembers(s.Ctx, domain.ListOrgMembersInput{OrgID: "org-kappa", Limit: 100})

	s.NoError(err)
	s.Equal(int64(0), total)
	s.Empty(items)
}
