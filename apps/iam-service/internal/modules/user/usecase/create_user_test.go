package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
	mockkafka "github.com/vtuanjsorg/monorepo/libs/go/kafka/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
	"go.uber.org/mock/gomock"
)

func TestCommand_RegisterUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = testutil.StubTxCtx(ctx)

	type testSuite struct {
		sut       *command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &command{users: mu}, mockUsers: mu}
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

	t.Run("return user output when registration succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass", Name: "Test User"}
		saved := &domain.User{ID: "u1", Email: "test@example.com", Name: "Test User"}
		s.mockUsers.EXPECT().InsertUser(gomock.Any(), gomock.Any()).Return(saved, nil)
		s.mockUsers.EXPECT().SaveCode(gomock.Any(), gomock.Any()).Return(nil)
		// act
		out, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "test@example.com", out.Email)
	})
}

// TestCommand_RegisterUser_PublishesEvent asserts that a successful
// registration publishes a UserRegisteredEvent on the right topic, using the
// gomock Kafka publisher to capture and inspect the message.
func TestCommand_RegisterUser_PublishesEvent(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	ctx = testutil.StubTxCtx(ctx)
	ctrl := gomock.NewController(t)
	mu := mock_user_domain.NewMockUserRepository(ctrl)
	pub := mockkafka.NewMockPublisher(ctrl)
	sut := &command{users: mu, publisher: pub}

	saved := &domain.User{ID: "u1", Email: "new@example.com", Name: "New User"}
	mu.EXPECT().InsertUser(gomock.Any(), gomock.Any()).Return(saved, nil)
	mu.EXPECT().SaveCode(gomock.Any(), gomock.Any()).Return(nil)

	var got kafka.Message
	pub.EXPECT().Publish(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, msgs ...kafka.Message) error {
			got = msgs[0]
			return nil
		})

	// act
	_, err := sut.RegisterUser(ctx, domain.CreateInput{Email: "new@example.com", Password: "pass", Name: "New User"})

	// assert
	assert.Nil(t, err)
	assert.Equal(t, domain.TopicUserRegistered, got.Topic)
	assert.Equal(t, []byte("u1"), got.Key)
	var ev domain.UserRegisteredEvent
	assert.NoError(t, json.Unmarshal(got.Value, &ev))
	assert.Equal(t, "u1", ev.UserID)
	assert.Equal(t, "new@example.com", ev.Email)
	assert.Equal(t, "New User", ev.Name)
}
