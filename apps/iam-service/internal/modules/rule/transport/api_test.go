package transport

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"google.golang.org/protobuf/types/known/structpb"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	mock_rule_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain/mock"
	ruledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/db"
	mock_rule_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/mock"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

// The handler runs on the real usecases; only the repository and querier are
// mocked. ctx carries a stub tx so query reads resolve a DB without a pool.

type testSuite struct {
	sut      *Handler
	mockRepo *mock_rule_domain.MockRuleRepository
	mockQ    *mock_rule_repo.MockQuerier
}

func newSuite(ctrl *gomock.Controller) *testSuite {
	repo := mock_rule_domain.NewMockRuleRepository(ctrl)
	q := mock_rule_repo.NewMockQuerier(ctrl)
	h := NewHandler(usecase.NewCommand(repo), usecase.NewQuery(nil, q))
	return &testSuite{sut: h, mockRepo: repo, mockQ: q}
}

func newCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return testutil.StubTxCtx(ctx)
}

// applyMutate stands in for RetryUpdate*: it runs the usecase's mutateFn on
// the stored aggregate and returns the mutated value.
func applyMutate[T any](stored *T) func(context.Context, string, func(*T) error) (*T, error) {
	return func(_ context.Context, _ string, fn func(*T) error) (*T, error) {
		if err := fn(stored); err != nil {
			return nil, err
		}
		return stored, nil
	}
}

func notFound(key string) error { return errs.NewNotFoundError(key, "not found", nil) }

func dbErr() error { return errs.NewInternalError("DB_ERROR", "db error", nil) }

func bytesPtr(s string) *[]byte {
	b := []byte(s)
	return &b
}

// ── RuleLabel ──────────────────────────────────────────────────────

func TestRuleHandler_CreateRuleLabel(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)

	t.Run("return already exists when key is taken", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().InsertRuleLabel(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewDuplicateError("RULE_LABEL_ALREADY_EXISTS", "duplicate", nil))
		// act
		resp, err := s.sut.CreateRuleLabel(ctx, connect.NewRequest(&iamv1.CreateRuleLabelRequest{Key: "k"}))
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeAlreadyExists, connect.CodeOf(err))
	})

	t.Run("return label on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		req := connect.NewRequest(&iamv1.CreateRuleLabelRequest{Key: "discount", Name: "Discount", DefaultOutput: structpb.NewBoolValue(false)})
		s.mockRepo.EXPECT().InsertRuleLabel(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, l *domain.RuleLabel) (*domain.RuleLabel, error) {
				saved := *l
				saved.ID = "label-1"
				return &saved, nil
			})
		// act
		resp, err := s.sut.CreateRuleLabel(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "label-1", resp.Msg.RuleLabel.Id)
		assert.Equal(t, "discount", resp.Msg.RuleLabel.Key)
		assert.Equal(t, false, resp.Msg.RuleLabel.DefaultOutput.GetBoolValue())
	})
}

func TestRuleHandler_UpdateRuleLabel(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.UpdateRuleLabelRequest{Id: "label-1", Name: "Updated"})

	t.Run("return not found when label does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateRuleLabel(gomock.Any(), "label-1", gomock.Any()).
			Return(nil, notFound("RULE_LABEL_NOT_FOUND"))
		// act
		resp, err := s.sut.UpdateRuleLabel(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return label on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateRuleLabel(gomock.Any(), "label-1", gomock.Any()).
			DoAndReturn(applyMutate(&domain.RuleLabel{ID: "label-1", Name: "Old"}))
		// act
		resp, err := s.sut.UpdateRuleLabel(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "Updated", resp.Msg.RuleLabel.Name)
	})
}

func TestRuleHandler_DeleteRuleLabel(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.DeleteRuleLabelRequest{Id: "label-1"})

	t.Run("return not found when label does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateRuleLabel(gomock.Any(), "label-1", gomock.Any()).
			Return(nil, notFound("RULE_LABEL_NOT_FOUND"))
		// act
		resp, err := s.sut.DeleteRuleLabel(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return ok on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateRuleLabel(gomock.Any(), "label-1", gomock.Any()).
			DoAndReturn(applyMutate(&domain.RuleLabel{ID: "label-1"}))
		// act
		resp, err := s.sut.DeleteRuleLabel(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})
}

func TestRuleHandler_GetRuleLabel(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.GetRuleLabelRequest{Id: "label-1"})
	params := ruledb.GetRuleLabelByIDParams{ID: "label-1"}

	t.Run("return not found when label does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetRuleLabelByID(gomock.Any(), gomock.Any(), params).Return(nil, nil)
		// act
		resp, err := s.sut.GetRuleLabel(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return internal error when stored default output is not valid JSON", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetRuleLabelByID(gomock.Any(), gomock.Any(), params).
			Return(&ruledb.GetRuleLabelByIDRow{ID: "label-1", DefaultOutput: bytesPtr("{bad")}, nil)
		// act
		resp, err := s.sut.GetRuleLabel(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return label on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetRuleLabelByID(gomock.Any(), gomock.Any(), params).
			Return(&ruledb.GetRuleLabelByIDRow{ID: "label-1", Key: "discount", DefaultOutput: bytesPtr(`"none"`)}, nil)
		// act
		resp, err := s.sut.GetRuleLabel(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "label-1", resp.Msg.RuleLabel.Id)
		assert.Equal(t, "none", resp.Msg.RuleLabel.DefaultOutput.GetStringValue())
	})
}

func TestRuleHandler_ListRuleLabels(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ListRuleLabelsRequest{})

	t.Run("return internal error when query fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListRuleLabels(gomock.Any(), gomock.Any()).Return(nil, dbErr())
		// act
		resp, err := s.sut.ListRuleLabels(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return internal error when a stored default output is not valid JSON", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListRuleLabels(gomock.Any(), gomock.Any()).
			Return([]ruledb.ListRuleLabelsRow{{ID: "label-1", DefaultOutput: bytesPtr("{bad")}}, nil)
		// act
		resp, err := s.sut.ListRuleLabels(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return labels on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListRuleLabels(gomock.Any(), gomock.Any()).
			Return([]ruledb.ListRuleLabelsRow{{ID: "label-1"}, {ID: "label-2"}}, nil)
		// act
		resp, err := s.sut.ListRuleLabels(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.RuleLabels, 2)
		assert.Equal(t, "label-1", resp.Msg.RuleLabels[0].Id)
		assert.Nil(t, resp.Msg.RuleLabels[0].DefaultOutput)
	})
}

// ── Rule ───────────────────────────────────────────────────────────

func TestRuleHandler_CreateRule(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)

	t.Run("return invalid argument when name is not a slug", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		req := connect.NewRequest(&iamv1.CreateRuleRequest{LabelId: "label-1", Name: "bad name", OutputExpr: "true"})
		// act
		resp, err := s.sut.CreateRule(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	})

	t.Run("return rule with clauses when builder condition compiles", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		req := connect.NewRequest(&iamv1.CreateRuleRequest{
			LabelId:    "label-1",
			Name:       "rule_one",
			OrgId:      "org-1",
			OutputExpr: "true",
			Clauses:    []*iamv1.RuleClause{{Field: "price", Op: ">=", Value: structpb.NewNumberValue(100)}},
		})
		s.mockRepo.EXPECT().ListRuleLabelFields(gomock.Any(), "label-1").
			Return([]domain.RuleLabelField{{Key: "price", FieldType: string(domain.FieldTypeNumber)}}, nil)
		s.mockRepo.EXPECT().InsertRule(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, r *domain.Rule) (*domain.Rule, error) {
				saved := *r
				saved.ID = "rule-1"
				return &saved, nil
			})
		// act
		resp, err := s.sut.CreateRule(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "rule-1", resp.Msg.Rule.Id)
		assert.Equal(t, "org-1", resp.Msg.Rule.OrgId)
		assert.Equal(t, "(price >= 100)", resp.Msg.Rule.ConditionExpr)
		assert.Len(t, resp.Msg.Rule.Clauses, 1)
		assert.Equal(t, "price", resp.Msg.Rule.Clauses[0].Field)
	})
}

func TestRuleHandler_UpdateRule(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.UpdateRuleRequest{Id: "rule-1", Priority: 5, ConditionExpr: "true", OutputExpr: "'gold'"})

	t.Run("return not found when rule does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateRule(gomock.Any(), "rule-1", gomock.Any()).
			Return(nil, notFound("RULE_NOT_FOUND"))
		// act
		resp, err := s.sut.UpdateRule(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return internal error when stored clauses are not valid JSON", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateRule(gomock.Any(), "rule-1", gomock.Any()).
			Return(&domain.Rule{ID: "rule-1", Clauses: []byte("{bad")}, nil)
		// act
		resp, err := s.sut.UpdateRule(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return rule on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateRule(gomock.Any(), "rule-1", gomock.Any()).
			DoAndReturn(applyMutate(&domain.Rule{ID: "rule-1", LabelID: "label-1", Priority: 1}))
		// act
		resp, err := s.sut.UpdateRule(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(5), resp.Msg.Rule.Priority)
		assert.Equal(t, "'gold'", resp.Msg.Rule.OutputExpr)
	})
}

func TestRuleHandler_DeleteRule(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.DeleteRuleRequest{Id: "rule-1"})

	t.Run("return not found when rule does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateRule(gomock.Any(), "rule-1", gomock.Any()).
			Return(nil, notFound("RULE_NOT_FOUND"))
		// act
		resp, err := s.sut.DeleteRule(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return ok on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateRule(gomock.Any(), "rule-1", gomock.Any()).
			DoAndReturn(applyMutate(&domain.Rule{ID: "rule-1"}))
		// act
		resp, err := s.sut.DeleteRule(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})
}

func TestRuleHandler_ListRules(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ListRulesRequest{LabelId: "label-1"})
	params := ruledb.ListRulesByLabelParams{LabelID: "label-1"}

	t.Run("return internal error when query fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListRulesByLabel(gomock.Any(), gomock.Any(), params).Return(nil, dbErr())
		// act
		resp, err := s.sut.ListRules(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return internal error when stored clauses are not valid JSON", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListRulesByLabel(gomock.Any(), gomock.Any(), params).
			Return([]ruledb.ListRulesByLabelRow{{ID: "rule-1", ClausesJson: bytesPtr("{bad")}}, nil)
		// act
		resp, err := s.sut.ListRules(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return rules on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListRulesByLabel(gomock.Any(), gomock.Any(), params).Return([]ruledb.ListRulesByLabelRow{{
			ID:          "rule-1",
			LabelID:     "label-1",
			OrgName:     "Acme",
			ClausesJson: bytesPtr(`{"logic":"AND","clauses":[{"field":"price","op":">=","value":100}]}`),
		}}, nil)
		// act
		resp, err := s.sut.ListRules(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Rules, 1)
		assert.Equal(t, "rule-1", resp.Msg.Rules[0].Id)
		assert.Equal(t, "Acme", resp.Msg.Rules[0].OrgName)
		assert.Equal(t, "AND", resp.Msg.Rules[0].ClauseLogic)
		assert.Equal(t, float64(100), resp.Msg.Rules[0].Clauses[0].Value.GetNumberValue())
	})
}

func TestRuleHandler_EvaluateLabel(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)

	t.Run("return not found when label does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetRuleLabelByKey(gomock.Any(), gomock.Any(), ruledb.GetRuleLabelByKeyParams{Key: "discount"}).
			Return(nil, nil)
		// act
		resp, err := s.sut.EvaluateLabel(ctx, connect.NewRequest(&iamv1.EvaluateLabelRequest{LabelKey: "discount"}))
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return matched rule output when a rule matches", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		facts, _ := structpb.NewStruct(map[string]any{"price": 150})
		name := "rule_one"
		s.mockQ.EXPECT().GetRuleLabelByKey(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&ruledb.GetRuleLabelByKeyRow{ID: "label-1", Key: "discount"}, nil)
		s.mockQ.EXPECT().ListRulesForEval(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]ruledb.ListRulesForEvalRow{{ID: "rule-1", Name: &name, ConditionExpr: "price > 100", OutputExpr: "'gold'"}}, nil)
		// act
		resp, err := s.sut.EvaluateLabel(ctx, connect.NewRequest(&iamv1.EvaluateLabelRequest{LabelKey: "discount", OrgId: "org-1", Facts: facts}))
		// assert
		assert.NoError(t, err)
		assert.True(t, resp.Msg.Matched)
		assert.Equal(t, "rule-1", resp.Msg.RuleId)
		assert.Equal(t, "rule_one", resp.Msg.RuleName)
		assert.Equal(t, "gold", resp.Msg.Output.GetStringValue())
	})
}

// ── RuleLabelField ─────────────────────────────────────────────────

func TestRuleHandler_CreateRuleLabelField(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)

	t.Run("return invalid argument when field type is unknown", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		req := connect.NewRequest(&iamv1.CreateRuleLabelFieldRequest{LabelId: "label-1", Key: "price", FieldType: "BOGUS"})
		// act
		resp, err := s.sut.CreateRuleLabelField(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	})

	t.Run("return field on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		req := connect.NewRequest(&iamv1.CreateRuleLabelFieldRequest{LabelId: "label-1", Key: "price", FieldType: string(domain.FieldTypeNumber), SortOrder: 2})
		s.mockRepo.EXPECT().InsertRuleLabelField(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, f *domain.RuleLabelField) (*domain.RuleLabelField, error) {
				saved := *f
				saved.ID = "field-1"
				return &saved, nil
			})
		// act
		resp, err := s.sut.CreateRuleLabelField(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "field-1", resp.Msg.Field.Id)
		assert.Equal(t, "price", resp.Msg.Field.Key)
		assert.Equal(t, int32(2), resp.Msg.Field.SortOrder)
	})
}

func TestRuleHandler_UpdateRuleLabelField(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.UpdateRuleLabelFieldRequest{Id: "field-1", FieldType: string(domain.FieldTypeNumber), SortOrder: 3})

	t.Run("return not found when field does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateRuleLabelField(gomock.Any(), "field-1", gomock.Any()).
			Return(nil, notFound("RULE_LABEL_FIELD_NOT_FOUND"))
		// act
		resp, err := s.sut.UpdateRuleLabelField(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return field on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateRuleLabelField(gomock.Any(), "field-1", gomock.Any()).
			DoAndReturn(applyMutate(&domain.RuleLabelField{ID: "field-1", Key: "price", SortOrder: 1}))
		// act
		resp, err := s.sut.UpdateRuleLabelField(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(3), resp.Msg.Field.SortOrder)
	})
}

func TestRuleHandler_DeleteRuleLabelField(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.DeleteRuleLabelFieldRequest{Id: "field-1"})

	t.Run("return not found when field does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateRuleLabelField(gomock.Any(), "field-1", gomock.Any()).
			Return(nil, notFound("RULE_LABEL_FIELD_NOT_FOUND"))
		// act
		resp, err := s.sut.DeleteRuleLabelField(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return ok on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockRepo.EXPECT().RetryUpdateRuleLabelField(gomock.Any(), "field-1", gomock.Any()).
			DoAndReturn(applyMutate(&domain.RuleLabelField{ID: "field-1"}))
		// act
		resp, err := s.sut.DeleteRuleLabelField(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})
}

func TestRuleHandler_ListRuleLabelFields(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ListRuleLabelFieldsRequest{LabelId: "label-1"})
	params := ruledb.ListRuleLabelFieldsParams{LabelID: "label-1"}

	t.Run("return internal error when query fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListRuleLabelFields(gomock.Any(), gomock.Any(), params).Return(nil, dbErr())
		// act
		resp, err := s.sut.ListRuleLabelFields(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return internal error when stored options are not valid JSON", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListRuleLabelFields(gomock.Any(), gomock.Any(), params).
			Return([]ruledb.ListRuleLabelFieldsRow{{ID: "field-1", Options: bytesPtr("{bad")}}, nil)
		// act
		resp, err := s.sut.ListRuleLabelFields(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	})

	t.Run("return fields on success", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListRuleLabelFields(gomock.Any(), gomock.Any(), params).
			Return([]ruledb.ListRuleLabelFieldsRow{{ID: "field-1", LabelID: "label-1", Key: "price", FieldType: string(domain.FieldTypeNumber)}}, nil)
		// act
		resp, err := s.sut.ListRuleLabelFields(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Fields, 1)
		assert.Equal(t, "price", resp.Msg.Fields[0].Key)
	})
}

func TestRuleHandler_ListFieldOperators(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)

	t.Run("return operators per field type in stable order", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		// act
		resp, err := s.sut.ListFieldOperators(ctx, connect.NewRequest(&iamv1.ListFieldOperatorsRequest{}))
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.FieldOperators, 4)
		assert.Equal(t, string(domain.FieldTypeNumber), resp.Msg.FieldOperators[0].FieldType)
		assert.Len(t, resp.Msg.FieldOperators[0].Operators, len(domain.OperatorsByType[domain.FieldTypeNumber]))
	})
}
