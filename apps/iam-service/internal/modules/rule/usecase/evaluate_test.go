package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	ruledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/db"
	mock_rule_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_EvaluateLabel(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *query
		mockQ *mock_rule_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_rule_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:   &query{q: mockQ, engine: newRuleEngine()},
			mockQ: mockQ,
		}
	}

	t.Run("return not found when label does not exist", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetRuleLabelByKey(ctx, gomock.Any(), ruledb.GetRuleLabelByKeyParams{Key: "missing"}).Return(nil, nil)
		// act
		res, err := s.sut.EvaluateLabel(ctx, domain.EvaluateInput{LabelKey: "missing"})
		// assert
		assert.True(t, errs.IsNotFoundError(err))
		assert.Nil(t, res)
	})

	t.Run("return first matching rule output by priority order", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		secondName := "second_rule"
		s.mockQ.EXPECT().GetRuleLabelByKey(ctx, gomock.Any(), ruledb.GetRuleLabelByKeyParams{Key: "tier"}).
			Return(&ruledb.GetRuleLabelByKeyRow{ID: "label-1", Key: "tier"}, nil)
		s.mockQ.EXPECT().ListRulesForEval(ctx, gomock.Any(), ruledb.ListRulesForEvalParams{Key: "tier", OrgID: nil}).
			Return([]ruledb.ListRulesForEvalRow{
				{ID: "r1", ConditionExpr: "tenant == 'org-Z'", OutputExpr: "'first'"},
				{ID: "r2", Name: &secondName, ConditionExpr: "tenant == 'org-A'", OutputExpr: "'second'"},
			}, nil)
		// act
		res, err := s.sut.EvaluateLabel(ctx, domain.EvaluateInput{
			LabelKey: "tier",
			Facts:    map[string]any{"tenant": "org-A"},
		})
		// assert
		require.NoError(t, err)
		assert.True(t, res.Matched)
		assert.Equal(t, "r2", res.RuleID)
		assert.Equal(t, "second_rule", res.RuleName)
		assert.Equal(t, "second", res.Output)
	})

	t.Run("return default output when no rule matches", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		def := []byte(`"bronze"`)
		s.mockQ.EXPECT().GetRuleLabelByKey(ctx, gomock.Any(), ruledb.GetRuleLabelByKeyParams{Key: "tier"}).
			Return(&ruledb.GetRuleLabelByKeyRow{ID: "label-1", Key: "tier", DefaultOutput: &def}, nil)
		s.mockQ.EXPECT().ListRulesForEval(ctx, gomock.Any(), gomock.Any()).
			Return([]ruledb.ListRulesForEvalRow{
				{ID: "r1", ConditionExpr: "tenant == 'org-Z'", OutputExpr: "'gold'"},
			}, nil)
		// act
		res, err := s.sut.EvaluateLabel(ctx, domain.EvaluateInput{
			LabelKey: "tier",
			Facts:    map[string]any{"tenant": "org-A"},
		})
		// assert
		require.NoError(t, err)
		assert.False(t, res.Matched)
		assert.Empty(t, res.RuleID)
		assert.Equal(t, "bronze", res.Output)
	})

	t.Run("scope to caller tenant when tenant id is provided", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		tenant := "org-A"
		s.mockQ.EXPECT().GetRuleLabelByKey(ctx, gomock.Any(), ruledb.GetRuleLabelByKeyParams{Key: "fee"}).
			Return(&ruledb.GetRuleLabelByKeyRow{ID: "label-1", Key: "fee"}, nil)
		s.mockQ.EXPECT().ListRulesForEval(ctx, gomock.Any(), ruledb.ListRulesForEvalParams{Key: "fee", OrgID: &tenant}).
			Return([]ruledb.ListRulesForEvalRow{
				{ID: "r1", ConditionExpr: "price > total * 0.10", OutputExpr: "price * 0.02"},
			}, nil)
		// act
		res, err := s.sut.EvaluateLabel(ctx, domain.EvaluateInput{
			LabelKey: "fee",
			OrgID:    "org-A",
			Facts:    map[string]any{"price": 120.0, "total": 1000.0},
		})
		// assert
		require.NoError(t, err)
		assert.True(t, res.Matched)
		assert.Equal(t, "r1", res.RuleID)
		assert.Equal(t, 2.4, res.Output)
	})
}
