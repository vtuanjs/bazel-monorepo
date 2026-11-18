package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/constants"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	mockdatabase "github.com/vtuanjsorg/monorepo/libs/go/database/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/outbox"
	mockoutbox "github.com/vtuanjsorg/monorepo/libs/go/outbox/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

func TestCommand_RegisterUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = testutil.StubTxCtx(ctx)

	type testSuite struct {
		sut        *Command
		mockUsers  *mock_user_domain.MockUserRepository
		mockOutbox *mockoutbox.MockOutboxEvents
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		mo := mockoutbox.NewMockOutboxEvents(ctrl)
		return &testSuite{sut: &Command{users: mu, outbox: mo}, mockUsers: mu, mockOutbox: mo}
	}

	t.Run("return error when save user fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass"}
		s.mockUsers.EXPECT().InsertUser(gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.Error(t, err)
	})

	t.Run("return error when email already exists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass"}
		s.mockUsers.EXPECT().InsertUser(gomock.Any(), gomock.Any()).Return(nil, errs.NewDuplicateError("EMAIL_ALREADY_EXISTS", "email already registered", nil))
		// act
		_, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.True(t, errs.IsDuplicateError(err))
	})

	t.Run("return error when outbox insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange — a failed outbox write must roll back the whole registration.
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass", Name: "Test User"}
		saved := &domain.User{ID: "u1", Email: "test@example.com", Name: "Test User"}
		s.mockUsers.EXPECT().InsertUser(gomock.Any(), gomock.Any()).Return(saved, nil)
		s.mockUsers.EXPECT().SaveCode(gomock.Any(), gomock.Any()).Return(nil)
		s.mockOutbox.EXPECT().Insert(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("outbox error"))
		// act
		_, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output when registration succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass", Name: "Test User"}
		saved := &domain.User{ID: "u1", Email: "test@example.com", Name: "Test User"}
		s.mockUsers.EXPECT().InsertUser(gomock.Any(), gomock.Any()).Return(saved, nil)
		s.mockUsers.EXPECT().SaveCode(gomock.Any(), gomock.Any()).Return(nil)
		s.mockOutbox.EXPECT().Insert(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
		// act
		out, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "test@example.com", out.Email)
	})
}

// TestCommand_RegisterUser_WritesOutboxEvent asserts that a successful
// registration writes a UserRegisteredEvent to the transactional outbox on the
// right topic, capturing the OutboxEventInsert to inspect its fields.
func TestCommand_RegisterUser_WritesOutboxEvent(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	ctx = testutil.StubTxCtx(ctx)
	ctrl := gomock.NewController(t)
	mu := mock_user_domain.NewMockUserRepository(ctrl)
	mo := mockoutbox.NewMockOutboxEvents(ctrl)
	sut := &Command{users: mu, outbox: mo}

	saved := &domain.User{ID: "u1", Email: "new@example.com", Name: "New User"}
	mu.EXPECT().InsertUser(gomock.Any(), gomock.Any()).Return(saved, nil)
	mu.EXPECT().SaveCode(gomock.Any(), gomock.Any()).Return(nil)

	var got outbox.InsertInput
	mo.EXPECT().Insert(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ any, in outbox.InsertInput) error {
			got = in
			return nil
		})

	// act
	_, err := sut.RegisterUser(ctx, domain.CreateInput{Email: "new@example.com", Password: "pass", Name: "New User"})

	// assert
	assert.Nil(t, err)
	assert.Equal(t, constants.TopicUserRegistered, got.AggregateType)
	assert.Equal(t, domain.UserRegisteredType, got.EventType)
	assert.NotNil(t, got.AggregateID)
	assert.Equal(t, "u1", *got.AggregateID)
	ev, ok := got.Payload.(domain.UserRegisteredEvent)
	assert.True(t, ok)
	assert.Equal(t, "u1", ev.UserID)
	assert.Equal(t, "new@example.com", ev.Email)
	assert.Equal(t, "New User", ev.Name)
}

func TestCommand_VerifyEmail(t *testing.T) {
	t.Parallel()
	// Carry a stub tx so command.VerifyEmail's transaction.WithTx runs its
	// callback inline (the command's db pool is nil in unit tests).
	ctx := testutil.StubTxCtx(context.Background())

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
		mockPool  *mockdatabase.MockPool
		mockTx    *mockdatabase.MockDBTX
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		mockPool := mockdatabase.NewMockPool(ctrl)
		mockTx := mockdatabase.NewMockDBTX(ctrl)
		return &testSuite{sut: &Command{db: mockPool, users: mu}, mockUsers: mu, mockPool: mockPool, mockTx: mockTx}
	}

	t.Run("return error when code not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "bad-code", domain.CodeKindEmailVerification).Return(nil, errs.NewNotFoundError("USER_CODE_NOT_FOUND", "user code not found", nil))
		// act
		_, err := s.sut.VerifyEmail(ctx, "bad-code")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when code already used", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		now := time.Now()
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour), UsedAt: &now}
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "used-code", domain.CodeKindEmailVerification).Return(uc, nil)
		// act
		_, err := s.sut.VerifyEmail(ctx, "used-code")
		// assert
		assert.True(t, errs.IsConflictError(err))
	})

	t.Run("return db error when loading the code fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindEmailVerification).Return(nil, errors.New("db down"))
		// act
		_, err := s.sut.VerifyEmail(ctx, "code")
		// assert
		assert.EqualError(t, err, "db down")
	})

	t.Run("return not found without consuming when code is expired", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange — no MarkCodeUsed / RetryUpdateUser expected
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(-time.Minute)}
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindEmailVerification).Return(uc, nil)
		// act
		_, err := s.sut.VerifyEmail(ctx, "code")
		// assert
		assert.True(t, errs.IsKey(err, "USER_CODE_NOT_FOUND"))
	})

	t.Run("return already used without updating user when a concurrent request consumed the code", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange — MarkCodeUsed loses the race; RetryUpdateUser must not run
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindEmailVerification).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").
			Return(errs.NewConflictError("USER_CODE_ALREADY_USED", "code already used or expired", nil))
		// act
		_, err := s.sut.VerifyEmail(ctx, "code")
		// assert
		assert.True(t, errs.IsKey(err, "USER_CODE_ALREADY_USED"))
	})

	t.Run("return error when marking code used fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindEmailVerification).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").Return(errors.New("db error"))
		// act
		_, err := s.sut.VerifyEmail(ctx, "code")
		// assert
		assert.Error(t, err)
	})

	t.Run("return error when account already active", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindEmailVerification).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").Return(nil)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).
			DoAndReturn(mutateReturn(&domain.User{ID: "u1", Activated: true}))
		// act
		_, err := s.sut.VerifyEmail(ctx, "code")
		// assert
		assert.True(t, errs.IsConflictError(err))
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindEmailVerification).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").Return(nil)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.VerifyEmail(ctx, "code")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output when email verified", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindEmailVerification).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").Return(nil)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).
			DoAndReturn(mutateReturn(&domain.User{ID: "u1", Email: "user@test.com", Activated: false}))
		// act
		out, err := s.sut.VerifyEmail(ctx, "code")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "u1", out.ID)
		assert.True(t, out.Activated)
		assert.NotNil(t, out.UpdatedAt)
	})

	t.Run("begin and commit a transaction on db when ctx carries no transaction", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange — plain ctx (no tx) so WithTx must open one on the injected db
		s := newSuite(ctrl)
		noTxCtx := context.Background()
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockPool.EXPECT().Begin(gomock.Any()).Return(s.mockTx, nil)
		s.mockTx.EXPECT().Commit(gomock.Any()).Return(nil)
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindEmailVerification).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").Return(nil)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).
			DoAndReturn(mutateReturn(&domain.User{ID: "u1", Activated: false}))
		// act
		_, err := s.sut.VerifyEmail(noTxCtx, "code")
		// assert — ctrl.Finish() verifies Begin and Commit were each called exactly once
		assert.Nil(t, err)
	})

	t.Run("roll back the db transaction when marking code used fails and ctx carries no transaction", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange — plain ctx (no tx) so WithTx must open one on the injected db
		s := newSuite(ctrl)
		noTxCtx := context.Background()
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockPool.EXPECT().Begin(gomock.Any()).Return(s.mockTx, nil)
		s.mockTx.EXPECT().Rollback(gomock.Any()).Return(nil)
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindEmailVerification).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").Return(errors.New("db error"))
		// act
		_, err := s.sut.VerifyEmail(noTxCtx, "code")
		// assert — ctrl.Finish() verifies Begin and Rollback were each called exactly once
		assert.Error(t, err)
	})
}

func TestCommand_ResendVerification(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{users: mu}, mockUsers: mu}
	}

	t.Run("return nil when email not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindByEmail(gomock.Any(), "unknown@test.com").Return(nil, errors.New("not found"))
		// act
		err := s.sut.ResendVerification(ctx, "unknown@test.com")
		// assert
		assert.Nil(t, err)
	})

	t.Run("return nil when user already activated", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Activated: true}
		s.mockUsers.EXPECT().FindByEmail(ctx, "user@test.com").Return(u, nil)
		// act
		err := s.sut.ResendVerification(ctx, "user@test.com")
		// assert
		assert.Nil(t, err)
	})

	t.Run("return nil and save verification code when user not activated", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Activated: false}
		s.mockUsers.EXPECT().FindByEmail(ctx, "user@test.com").Return(u, nil)
		s.mockUsers.EXPECT().SaveCode(ctx, gomock.Any()).Return(nil)
		// act
		err := s.sut.ResendVerification(ctx, "user@test.com")
		// assert
		assert.Nil(t, err)
	})
}
