package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	mock_rule_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_CreateRuleLabel(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut      *command
		mockRepo *mock_rule_domain.MockRuleRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		repo := mock_rule_domain.NewMockRuleRepository(ctrl)
		return &testSuite{
			sut:      &command{repo: repo, engine: newRuleEngine()},
			mockRepo: repo,
		}
	}

	in := domain.CreateRuleLabelInput{Key: "shipping_fee", Name: "Shipping Fee"}

	t.Run("return error when insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().InsertRuleLabel(ctx, gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateRuleLabel(ctx, in)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return duplicate error when key already exists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().InsertRuleLabel(ctx, gomock.Any()).Return(nil, errs.NewDuplicateError("RULE_LABEL_KEY_ALREADY_EXISTS", "dup", nil))
		// act
		out, err := s.sut.CreateRuleLabel(ctx, in)
		// assert
		assert.True(t, errs.IsDuplicateError(err))
		assert.Nil(t, out)
	})

	t.Run("return label output when create succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		saved := &domain.RuleLabel{ID: "label-1", Key: "shipping_fee", Name: "Shipping Fee", ResultStrategy: string(domain.FirstMatch)}
		s.mockRepo.EXPECT().InsertRuleLabel(ctx, gomock.Any()).Return(saved, nil)
		// act
		out, err := s.sut.CreateRuleLabel(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "label-1", out.ID)
		assert.Equal(t, "shipping_fee", out.Key)
	})
}
