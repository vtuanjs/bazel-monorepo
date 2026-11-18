//go:build integration

package usecase

import (
	"encoding/json"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/constants"
	eventstore "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/event_store"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type UserSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
}

func TestUserSuite(t *testing.T) {
	suite.Run(t, new(UserSuite))
}

func (s *UserSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *UserSuite) SetupTest() {
	s.DBSuite.SetupTest()

	// The state-change commands (ActivateUser/BlockUser/UnlockUser) write
	// updated_by_id = "actor-id" (the suite's auth claim), and users.updated_by_id
	// is a FK to users(id). Insert the actor row so those writes don't violate the
	// FK. It also backs GetCurrentUser, which reads UserIDFromCtx == "actor-id".
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated) VALUES ('actor-id', 'actor@test.internal', 'placeholder', 'Actor', true)
		 ON CONFLICT (id) DO NOTHING`,
	)
	s.Require().NoError(err)

	repo := userrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo, eventstore.NewOutboxEvents())
	s.qry = NewQuery(s.Pool, userdb.New())
}

// seedUserID reads a committed seed user's ID by email straight from the users
// table. Seed rows are committed before the per-test tx begins, so they are
// visible from either connection.
func (s *UserSuite) seedUserID(email string) string {
	var id string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT id FROM users WHERE email = $1`, email).Scan(&id))
	return id
}

// ── RegisterUser ───────────────────────────────────────────────────────────

func (s *UserSuite) TestRegisterUser_Success() {
	in := domain.CreateInput{
		Email:      "test.register@example.com",
		Password:   "Password123!",
		Name:       "John Doe",
		Salutation: "Mr",
		FirstName:  "John",
		LastName:   "Doe",
	}

	out, err := s.cmd.RegisterUser(s.Ctx, in)

	s.NoError(err)
	s.NotEmpty(out.ID)
	s.Equal(in.Email, out.Email)
	s.Equal(in.FirstName, out.FirstName)
	s.Equal(in.LastName, out.LastName)
	// New() defaults a freshly self-registered account to not-activated.
	s.False(out.Activated)

	// Verify the row was actually persisted — read columns straight from the
	// table (via s.Tx) rather than through the query usecase under test.
	var (
		email              string
		name               string
		firstName          *string
		lastName           *string
		salutation         *string
		activated          bool
		changePassRequired bool
		createdBy          *string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT email, name, first_name, last_name, salutation, activated, change_pass_required, created_by_id
		   FROM users WHERE id = $1`, out.ID,
	).Scan(&email, &name, &firstName, &lastName, &salutation, &activated, &changePassRequired, &createdBy))
	s.Equal(in.Email, email)
	s.Equal(in.Name, name)
	s.Require().NotNil(firstName)
	s.Equal(in.FirstName, *firstName)
	s.Require().NotNil(lastName)
	s.Equal(in.LastName, *lastName)
	s.Require().NotNil(salutation)
	s.Equal(in.Salutation, *salutation)
	s.False(activated)
	s.True(changePassRequired)
	// Self-registration has no authenticated actor — created_by_id stays NULL.
	s.Nil(createdBy)

	// The registration must have written a UserRegisteredEvent to the outbox in
	// the same transaction — read it back through s.Tx (the row is uncommitted,
	// so only the per-test tx sees it). A relay (Debezium) ships it to Kafka.
	var (
		aggregateType string
		aggregateID   *string
		eventType     string
		payload       []byte
		headerUserID  string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT aggregate_type, aggregate_id, event_type, payload, header_user_id
		   FROM outbox_events WHERE aggregate_id = $1`, out.ID,
	).Scan(&aggregateType, &aggregateID, &eventType, &payload, &headerUserID))
	s.Equal(constants.TopicUserRegistered, aggregateType)
	s.Require().NotNil(aggregateID)
	s.Equal(out.ID, *aggregateID)
	s.Equal(domain.UserRegisteredType, eventType)

	var ev domain.UserRegisteredEvent
	s.Require().NoError(json.Unmarshal(payload, &ev))
	s.Equal(out.ID, ev.UserID)
	s.Equal(in.Email, ev.Email)
	s.Equal(in.Name, ev.Name)
}

func (s *UserSuite) TestRegisterUser_DuplicateEmail() {
	in := domain.CreateInput{
		Email:    "duplicate@example.com",
		Password: "Password123!",
		Name:     "Jane Doe",
	}
	_, err := s.cmd.RegisterUser(s.Ctx, in)
	s.Require().NoError(err)

	// act — register the same email again
	_, err = s.cmd.RegisterUser(s.Ctx, in)

	s.True(errs.IsDuplicateError(err))
}

// ── GetByID ────────────────────────────────────────────────────────────────

func (s *UserSuite) TestGetByID_Success() {
	id := s.seedUserID("alice@vtuan.js")

	out, err := s.qry.GetByID(s.Ctx, id)

	s.NoError(err)
	s.Equal(id, out.ID)
	s.Equal("alice@vtuan.js", out.Email)
	s.Equal("Alice Johnson", out.Name)
	s.True(out.Activated)
}

func (s *UserSuite) TestGetByID_NotFound() {
	_, err := s.qry.GetByID(s.Ctx, "nonexistent-user-id")

	s.True(errs.IsNotFoundError(err))
}

// ── GetCurrentUser ─────────────────────────────────────────────────────────

func (s *UserSuite) TestGetCurrentUser_Success() {
	// The suite ctx carries auth claims with user id "actor-id"; SetupTest
	// inserts that row, so GetCurrentUser resolves it from context.
	out, err := s.qry.GetCurrentUser(s.Ctx, "")

	s.NoError(err)
	s.Equal("actor-id", out.User.ID)
	s.Equal("actor@test.internal", out.User.Email)
	s.Nil(out.Org)
	s.Empty(out.OrgRoles)
}

func (s *UserSuite) TestGetCurrentUser_WithOrgAndRoles() {
	// Two live roles (returned ordered by name) and one soft-deleted role
	// assignment that must not show up.
	for _, q := range []string{
		`INSERT INTO organizations (id, code, name, logo_url) VALUES ('it-org', 'IT_ORG', 'IT Org', 'https://x/logo.png')`,
		`INSERT INTO roles (id, name) VALUES ('it-role-b', 'IT_ROLE_B'), ('it-role-a', 'IT_ROLE_A'), ('it-role-x', 'IT_ROLE_X')`,
		`INSERT INTO org_members (id, org_id, user_id) VALUES ('it-member', 'it-org', 'actor-id')`,
		`INSERT INTO org_member_roles (org_member_id, role_id) VALUES ('it-member', 'it-role-b'), ('it-member', 'it-role-a')`,
		`INSERT INTO org_member_roles (org_member_id, role_id, deleted_at) VALUES ('it-member', 'it-role-x', now())`,
	} {
		_, err := s.Tx.Exec(s.Ctx, q)
		s.Require().NoError(err)
	}

	out, err := s.qry.GetCurrentUser(s.Ctx, "it-org")

	s.Require().NoError(err)
	s.Equal("actor-id", out.User.ID)
	s.Equal(&domain.OrgInfo{ID: "it-org", Name: "IT Org", Code: "IT_ORG", LogoURL: "https://x/logo.png"}, out.Org)
	s.Equal([]domain.OrgRoleInfo{{ID: "it-role-a", Name: "IT_ROLE_A"}, {ID: "it-role-b", Name: "IT_ROLE_B"}}, out.OrgRoles)
}

func (s *UserSuite) TestGetCurrentUser_UnknownOrg() {
	out, err := s.qry.GetCurrentUser(s.Ctx, "no-such-org")

	s.Require().NoError(err)
	s.Equal("actor-id", out.User.ID)
	s.Nil(out.Org)
	s.Empty(out.OrgRoles)
}

// ── List ───────────────────────────────────────────────────────────────────

func (s *UserSuite) TestList_ReturnsSeedUsers() {
	out, total, err := s.qry.List(s.Ctx, domain.ListInput{Limit: 100})

	s.NoError(err)
	s.NotNil(out)
	s.Greater(total, int64(0))
	s.NotEmpty(out)
}

func (s *UserSuite) TestList_FilterByRole() {
	role := "INTERNAL_ADMIN"

	out, total, err := s.qry.List(s.Ctx, domain.ListInput{Role: &role, Limit: 100})

	s.NoError(err)
	s.Greater(total, int64(0))
	// Every returned user must carry the filtered role.
	for _, u := range out {
		s.NotEmpty(u.Role)
		s.Equal(domain.UserRole(role), u.Role)
	}
}

func (s *UserSuite) TestList_FilterByActivated() {
	activated := false

	out, total, err := s.qry.List(s.Ctx, domain.ListInput{Activated: &activated, Limit: 100})

	s.NoError(err)
	// Seed includes inactive.user@vtuan.js (activated=false).
	s.Greater(total, int64(0))
	for _, u := range out {
		s.False(u.Activated)
	}
}

func (s *UserSuite) TestList_Pagination() {
	// Skip far beyond the total — the page is empty but the count is unaffected.
	out, total, err := s.qry.List(s.Ctx, domain.ListInput{Limit: 50, Offset: 10000})

	s.NoError(err)
	s.Greater(total, int64(0))
	s.Empty(out)
}

// ── ActivateUser ───────────────────────────────────────────────────────────

func (s *UserSuite) TestActivateUser_Success() {
	id := s.seedUserID("inactive.user@vtuan.js")

	out, err := s.cmd.ActivateUser(s.Ctx, id)

	s.NoError(err)
	s.True(out.Activated)

	// Confirm the column flipped, reading straight from the table via s.Tx.
	var (
		activated bool
		updatedBy *string
		updatedAt *time.Time
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT activated, updated_by_id, updated_at FROM users WHERE id = $1`, id,
	).Scan(&activated, &updatedBy, &updatedAt))
	s.True(activated)
	s.Require().NotNil(updatedBy)
	s.Equal("actor-id", *updatedBy)
	// updated_at comes from the domain (MarkUpdated), not SQL now().
	s.Require().NotNil(updatedAt)
	s.Require().NotNil(out.UpdatedAt)
	s.True(out.UpdatedAt.Equal(*updatedAt))
}

func (s *UserSuite) TestActivateUser_NotFound() {
	_, err := s.cmd.ActivateUser(s.Ctx, "nonexistent-user-id")

	s.True(errs.IsNotFoundError(err))
}

// ── BlockUser ──────────────────────────────────────────────────────────────

func (s *UserSuite) TestBlockUser_Success() {
	id := s.seedUserID("bob@vtuan.js")

	out, err := s.cmd.BlockUser(s.Ctx, id)

	s.NoError(err)
	s.True(out.Locked)

	var (
		locked    bool
		updatedBy *string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT locked, updated_by_id FROM users WHERE id = $1`, id,
	).Scan(&locked, &updatedBy))
	s.True(locked)
	s.Require().NotNil(updatedBy)
	s.Equal("actor-id", *updatedBy)
}

func (s *UserSuite) TestBlockUser_NotFound() {
	_, err := s.cmd.BlockUser(s.Ctx, "nonexistent-user-id")

	s.True(errs.IsNotFoundError(err))
}

// ── UnlockUser ─────────────────────────────────────────────────────────────

func (s *UserSuite) TestUnlockUser_Success() {
	id := s.seedUserID("charlie@vtuan.js")

	// arrange — block first (into the per-test tx) so unlocking is observable
	_, err := s.cmd.BlockUser(s.Ctx, id)
	s.Require().NoError(err)

	// act
	out, err := s.cmd.UnlockUser(s.Ctx, id)

	s.NoError(err)
	s.False(out.Locked)

	var locked bool
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT locked FROM users WHERE id = $1`, id,
	).Scan(&locked))
	s.False(locked)
}

func (s *UserSuite) TestUnlockUser_NotFound() {
	_, err := s.cmd.UnlockUser(s.Ctx, "nonexistent-user-id")

	s.True(errs.IsNotFoundError(err))
}

// ── Delete ─────────────────────────────────────────────────────────────────

func (s *UserSuite) TestDelete_Success() {
	id := s.seedUserID("diana@vtuan.js")

	err := s.cmd.Delete(s.Ctx, id)

	s.NoError(err)

	// Soft delete — deleted_at is set and the row is no longer loadable for read.
	var deletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM users WHERE id = $1`, id,
	).Scan(&deletedAt))
	s.NotNil(deletedAt)

	// GetByID filters deleted_at IS NULL, so the row is gone from the read path.
	_, err = s.qry.GetByID(s.Ctx, id)
	s.True(errs.IsNotFoundError(err))
}

func (s *UserSuite) TestDelete_NotFound() {
	err := s.cmd.Delete(s.Ctx, "nonexistent-user-id")

	s.True(errs.IsNotFoundError(err))
}

// ── ResetPassword ──────────────────────────────────────────────────────────

// insertResetCode creates a user and a PASSWORD_RESET code for it inside the
// per-test tx, returning (userID, code).
func (s *UserSuite) insertResetCode(suffix string, expiresAt time.Time) (string, string) {
	userID := "reset-user-" + suffix
	code := "reset-code-" + suffix
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, role, activated, change_pass_required)
		 VALUES ($1, $2, 'old-hash', 'Reset User', 'USER', true, true)`,
		userID, userID+"@test.internal",
	)
	s.Require().NoError(err)
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO user_codes (id, user_id, code, kind, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5, now())`,
		"uc-"+suffix, userID, code, domain.CodeKindPasswordReset, expiresAt,
	)
	s.Require().NoError(err)
	return userID, code
}

func (s *UserSuite) TestResetPassword_Success() {
	userID, code := s.insertResetCode("ok", time.Now().Add(time.Hour))

	out, err := s.cmd.ResetPassword(s.Ctx, code, "new-password")

	s.Require().NoError(err)
	s.False(out.ChangePassRequired)
	var (
		password   string
		changeReq  bool
		codeUsedAt *time.Time
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT password, change_pass_required FROM users WHERE id = $1`, userID,
	).Scan(&password, &changeReq))
	s.NotEqual("old-hash", password)
	s.False(changeReq)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT used_at FROM user_codes WHERE code = $1`, code,
	).Scan(&codeUsedAt))
	s.NotNil(codeUsedAt)
}

func (s *UserSuite) TestResetPassword_ExpiredCode() {
	userID, code := s.insertResetCode("expired", time.Now().Add(-time.Minute))

	_, err := s.cmd.ResetPassword(s.Ctx, code, "new-password")

	s.True(errs.IsKey(err, "USER_CODE_NOT_FOUND"))
	var password string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT password FROM users WHERE id = $1`, userID,
	).Scan(&password))
	s.Equal("old-hash", password)
}

func (s *UserSuite) TestResetPassword_CodeCannotBeReused() {
	userID, code := s.insertResetCode("reuse", time.Now().Add(time.Hour))
	_, err := s.cmd.ResetPassword(s.Ctx, code, "first-password")
	s.Require().NoError(err)
	var afterFirst string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT password FROM users WHERE id = $1`, userID,
	).Scan(&afterFirst))

	_, err = s.cmd.ResetPassword(s.Ctx, code, "second-password")

	s.True(errs.IsKey(err, "USER_CODE_ALREADY_USED"))
	var afterSecond string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT password FROM users WHERE id = $1`, userID,
	).Scan(&afterSecond))
	s.Equal(afterFirst, afterSecond)
}

func (s *UserSuite) TestMarkCodeUsed_SecondConsumeLoses() {
	_, code := s.insertResetCode("race", time.Now().Add(time.Hour))
	repo := userrepo.NewPostgres(s.Pool)
	uc, err := repo.FindCode(s.Ctx, code, domain.CodeKindPasswordReset)
	s.Require().NoError(err)

	// Both requests passed the early Validate check; only the atomic UPDATE decides.
	s.Require().NoError(repo.MarkCodeUsed(s.Ctx, uc.ID))
	err = repo.MarkCodeUsed(s.Ctx, uc.ID)

	s.True(errs.IsKey(err, "USER_CODE_ALREADY_USED"))
}

func (s *UserSuite) TestBlockUser_UserWithNullRole() {
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated)
		 VALUES ('null-role-user', 'null-role@test.internal', 'placeholder', 'No Role', true)`,
	)
	s.Require().NoError(err)

	_, err = s.cmd.BlockUser(s.Ctx, "null-role-user")

	s.Require().NoError(err)
	var (
		locked bool
		role   *string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT locked, role::text FROM users WHERE id = $1`, "null-role-user",
	).Scan(&locked, &role))
	s.True(locked)
	s.Nil(role)
}
