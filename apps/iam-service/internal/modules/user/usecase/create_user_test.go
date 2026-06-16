package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/outboxevent"
	mockoutbox "github.com/vtuanjsorg/monorepo/libs/go/outboxevent/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
	"go.uber.org/mock/gomock"
)

func TestCommand_RegisterUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = testutil.StubTxCtx(ctx)

	type testSuite struct {
		sut        *command
		mockUsers  *mock_user_domain.MockUserRepository
		mockOutbox *mockoutbox.MockOutboxEvents
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		mo := mockoutbox.NewMockOutboxEvents(ctrl)
		return &testSuite{sut: &command{users: mu, outbox: mo}, mockUsers: mu, mockOutbox: mo}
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
	sut := &command{users: mu, outbox: mo}

	saved := &domain.User{ID: "u1", Email: "new@example.com", Name: "New User"}
	mu.EXPECT().InsertUser(gomock.Any(), gomock.Any()).Return(saved, nil)
	mu.EXPECT().SaveCode(gomock.Any(), gomock.Any()).Return(nil)

	var got outboxevent.OutboxEventInsert
	mo.EXPECT().Insert(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ any, in outboxevent.OutboxEventInsert) error {
			got = in
			return nil
		})

	// act
	_, err := sut.RegisterUser(ctx, domain.CreateInput{Email: "new@example.com", Password: "pass", Name: "New User"})

	// assert
	assert.Nil(t, err)
	assert.Equal(t, domain.TopicUserRegistered, got.AggregateType)
	assert.Equal(t, "UserRegistered", got.EventType)
	assert.NotNil(t, got.AggregateID)
	assert.Equal(t, "u1", *got.AggregateID)
	ev, ok := got.Payload.(domain.UserRegisteredEvent)
	assert.True(t, ok)
	assert.Equal(t, "u1", ev.UserID)
	assert.Equal(t, "new@example.com", ev.Email)
	assert.Equal(t, "New User", ev.Name)
}
