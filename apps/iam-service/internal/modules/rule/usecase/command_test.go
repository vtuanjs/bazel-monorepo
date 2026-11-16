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

func TestCommand_CreateRule(t *testing.T) {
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

	validIn := domain.CreateRuleInput{
		LabelID:       "label-1",
		Name:          "rule_one",
		Priority:      10,
		ConditionExpr: "tenant in ['org-A', 'org-B']",
		OutputExpr:    "true",
		Enabled:       true,
	}

	t.Run("return validation error when name is empty", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — no repo call expected; name validation fails first
		in := validIn
		in.Name = ""
		// act
		out, err := s.sut.CreateRule(ctx, in)
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	t.Run("return validation error when name is not a key-like slug", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — uppercase + spaces are rejected before any repo call
		in := validIn
		in.Name = "ALPHA high amount"
		// act
		out, err := s.sut.CreateRule(ctx, in)
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	t.Run("return validation error when condition does not parse", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — no repo call expected; validation fails first
		in := validIn
		in.ConditionExpr = "tenant in"
		// act
		out, err := s.sut.CreateRule(ctx, in)
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})

	t.Run("return error when insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().InsertRule(ctx, gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateRule(ctx, validIn)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return rule output when create succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		saved := &domain.Rule{ID: "rule-1", LabelID: "label-1", Priority: 10, ConditionExpr: validIn.ConditionExpr, OutputExpr: "true", Enabled: true}
		s.mockRepo.EXPECT().InsertRule(ctx, gomock.Any()).Return(saved, nil)
		// act
		out, err := s.sut.CreateRule(ctx, validIn)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "rule-1", out.ID)
		assert.Equal(t, "label-1", out.LabelID)
	})

	t.Run("compile clauses to condition expr when builder condition is provided", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — builder path loads the label's fields, compiles, then inserts
		s.mockRepo.EXPECT().ListRuleLabelFields(ctx, "label-1").Return([]domain.RuleLabelField{
			{Key: "price", FieldType: string(domain.FieldTypeNumber)},
		}, nil)
		var inserted *domain.Rule
		s.mockRepo.EXPECT().InsertRule(ctx, gomock.Any()).
			DoAndReturn(func(_ context.Context, r *domain.Rule) (*domain.Rule, error) {
				inserted = r
				return r, nil
			})
		in := domain.CreateRuleInput{
			LabelID:    "label-1",
			Name:       "rule_one",
			OutputExpr: "true",
			Condition: &domain.RuleCondition{Clauses: []domain.RuleClause{
				{Field: "price", Op: ">=", Value: float64(100)},
			}},
		}
		// act
		out, err := s.sut.CreateRule(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "(price >= 100)", inserted.ConditionExpr)
		assert.NotEmpty(t, inserted.Clauses)
	})

	t.Run("return validation error when a clause is invalid for its field type", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — fields load, but "contains" is not valid for a NUMBER field
		s.mockRepo.EXPECT().ListRuleLabelFields(ctx, "label-1").Return([]domain.RuleLabelField{
			{Key: "price", FieldType: string(domain.FieldTypeNumber)},
		}, nil)
		in := domain.CreateRuleInput{
			LabelID:    "label-1",
			Name:       "rule_one",
			OutputExpr: "true",
			Condition: &domain.RuleCondition{Clauses: []domain.RuleClause{
				{Field: "price", Op: "contains", Value: float64(1)},
			}},
		}
		// act
		out, err := s.sut.CreateRule(ctx, in)
		// assert
		assert.True(t, errs.IsValidationError(err))
		assert.Nil(t, out)
	})
}
