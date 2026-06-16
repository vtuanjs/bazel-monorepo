package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/log/domain"
	mock_log_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/log/domain/mock"
)

func TestCommand_InsertAuditLog(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *command
		mockRepo *mock_log_domain.MockAuditLogRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_log_domain.NewMockAuditLogRepository(ctrl)
		return &testSuite{
			sut:      &command{repo: mockRepo},
			mockRepo: mockRepo,
		}
	}

	t.Run("return nil when batch is persisted", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		logs := []domain.AuditLog{{ID: "a"}, {ID: "b"}}
		s.mockRepo.EXPECT().BatchInsertAuditLogs(ctx, logs).Return(nil)
		// act
		err := s.sut.InsertAuditLog(ctx, logs)
		// assert
		assert.Nil(t, err)
	})

	t.Run("return error when repo fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		logs := []domain.AuditLog{{ID: "a"}}
		repoErr := errors.New("insert failed")
		s.mockRepo.EXPECT().BatchInsertAuditLogs(ctx, logs).Return(repoErr)
		// act
		err := s.sut.InsertAuditLog(ctx, logs)
		// assert
		assert.ErrorIs(t, err, repoErr)
	})
}
