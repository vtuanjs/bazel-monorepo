//go:build integration

package usecase

import (
	"context"
	"encoding/json"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type UserSuite struct {
	testutil.DBSuite
	cmd *command
	qry *query
	bus *testutil.InMemoryKafka // in-memory fake — no real broker needed in CI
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
	s.bus = testutil.NewInMemoryKafka()
	s.cmd = NewCommand(s.Pool, repo, s.bus)
	s.qry = NewQuery(s.Pool)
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

	// arrange — subscribe to the registration topic via the in-memory bus so we
	// can observe the published event without a real broker.
	received := make(chan domain.UserRegisteredEvent, 1)
	subCtx, stop := context.WithCancel(s.Ctx)
	defer stop()
	go func() {
		_ = s.bus.Subscribe(subCtx, kafka.SubscribeConfig{Topic: domain.TopicUserRegistered}, func(_ context.Context, m kafka.Message, _ kafka.NextFunc) error {
			var ev domain.UserRegisteredEvent
			if err := json.Unmarshal(m.Value, &ev); err != nil {
				return err
			}
			received <- ev
			return nil
		})
	}()
	s.bus.WaitForSubscribers(domain.TopicUserRegistered, 1)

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

	// The registration must have published a UserRegisteredEvent.
	select {
	case ev := <-received:
		s.Equal(out.ID, ev.UserID)
		s.Equal(in.Email, ev.Email)
		s.Equal(in.Name, ev.Name)
	case <-s.Ctx.Done():
		s.FailNow("did not receive UserRegisteredEvent")
	}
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
	out, err := s.qry.GetCurrentUser(s.Ctx)

	s.NoError(err)
	s.Equal("actor-id", out.ID)
	s.Equal("actor@test.internal", out.Email)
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
		s.Require().NotNil(u.Role)
		s.Equal(role, *u.Role)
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
	out, total, err := s.qry.List(s.Ctx, domain.ListInput{Limit: 50, Skip: 10000})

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
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT activated, updated_by_id FROM users WHERE id = $1`, id,
	).Scan(&activated, &updatedBy))
	s.True(activated)
	s.Require().NotNil(updatedBy)
	s.Equal("actor-id", *updatedBy)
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
