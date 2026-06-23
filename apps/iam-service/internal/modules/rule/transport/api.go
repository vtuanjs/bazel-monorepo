package transport

import (
	"context"
	"encoding/json"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
	"github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1/iamv1connect"
)

type Handler struct {
	cmd domain.RuleCommandPort
	qry domain.RuleQueryPort
}

var _ iamv1connect.RuleServiceHandler = (*Handler)(nil)

func NewHandler(cmd domain.RuleCommandPort, qry domain.RuleQueryPort) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

// ── proto ↔ domain helpers ────────────────────────────────────────

func tenantPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// valueToJSON encodes a protobuf Value as the raw JSON we persist; nil → nil.
func valueToJSON(v *structpb.Value) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	return json.Marshal(v.AsInterface())
}

// jsonToValue decodes persisted JSON back into a protobuf Value; empty → nil.
func jsonToValue(b []byte) (*structpb.Value, error) {
	if len(b) == 0 {
		return nil, nil
	}
	var a any
	if err := json.Unmarshal(b, &a); err != nil {
		return nil, err
	}
	return structpb.NewValue(a)
}

func toRuleLabelMsg(l *domain.RuleLabelOutput) (*iamv1.RuleLabelMessage, error) {
	defOut, err := jsonToValue(l.DefaultOutput)
	if err != nil {
		return nil, errs.NewInternalError("RULE_DEFAULT_OUTPUT_INVALID", "stored default output is not valid JSON", err)
	}
	return &iamv1.RuleLabelMessage{
		Id:             l.ID,
		Key:            l.Key,
		Name:           l.Name,
		Description:    l.Description,
		ResultStrategy: l.ResultStrategy,
		DefaultOutput:  defOut,
		CreatedAt:      timestamppb.New(l.CreatedAt),
		UpdatedAt:      timestamppb.New(l.UpdatedAt),
	}, nil
}

func toRuleMsg(r *domain.RuleOutput) (*iamv1.RuleMessage, error) {
	clauses, logic, err := clausesToProto(r.Clauses)
	if err != nil {
		return nil, errs.NewInternalError("RULE_CLAUSES_INVALID", "stored rule clauses are not valid JSON", err)
	}
	return &iamv1.RuleMessage{
		Id:            r.ID,
		LabelId:       r.LabelID,
		TenantId:      r.TenantID,
		Priority:      r.Priority,
		ConditionExpr: r.ConditionExpr,
		OutputExpr:    r.OutputExpr,
		Enabled:       r.Enabled,
		Description:   r.Description,
		Clauses:       clauses,
		ClauseLogic:   logic,
		CreatedAt:     timestamppb.New(r.CreatedAt),
		UpdatedAt:     timestamppb.New(r.UpdatedAt),
	}, nil
}

func toRuleLabelFieldMsg(f *domain.RuleLabelFieldOutput) (*iamv1.RuleLabelFieldMessage, error) {
	opts, err := jsonToValue(f.Options)
	if err != nil {
		return nil, errs.NewInternalError("RULE_FIELD_OPTIONS_INVALID", "stored field options are not valid JSON", err)
	}
	return &iamv1.RuleLabelFieldMessage{
		Id:        f.ID,
		LabelId:   f.LabelID,
		Key:       f.Key,
		Name:      f.Name,
		FieldType: f.FieldType,
		Options:   opts,
		Required:  f.Required,
		SortOrder: f.SortOrder,
		CreatedAt: timestamppb.New(f.CreatedAt),
		UpdatedAt: timestamppb.New(f.UpdatedAt),
	}, nil
}

// clausesToProto decodes a rule's stored RuleCondition JSON into proto clauses.
func clausesToProto(raw []byte) ([]*iamv1.RuleClause, string, error) {
	if len(raw) == 0 {
		return nil, "", nil
	}
	var cond domain.RuleCondition
	if err := json.Unmarshal(raw, &cond); err != nil {
		return nil, "", err
	}
	out := make([]*iamv1.RuleClause, len(cond.Clauses))
	for i, cl := range cond.Clauses {
		v, err := structpb.NewValue(cl.Value)
		if err != nil {
			return nil, "", err
		}
		out[i] = &iamv1.RuleClause{Field: cl.Field, Op: cl.Op, Value: v}
	}
	return out, cond.Logic, nil
}

// protoToCondition builds the structured condition from request clauses; nil
// when no clauses were supplied (advanced raw-CEL path).
func protoToCondition(clauses []*iamv1.RuleClause, logic string) *domain.RuleCondition {
	if len(clauses) == 0 {
		return nil
	}
	cl := make([]domain.RuleClause, len(clauses))
	for i, c := range clauses {
		var v any
		if c.Value != nil {
			v = c.Value.AsInterface()
		}
		cl[i] = domain.RuleClause{Field: c.Field, Op: c.Op, Value: v}
	}
	return &domain.RuleCondition{Logic: logic, Clauses: cl}
}

// ── RuleLabel RPCs ────────────────────────────────────────────────

func (h *Handler) CreateRuleLabel(
	ctx context.Context,
	req *connect.Request[iamv1.CreateRuleLabelRequest],
) (*connect.Response[iamv1.CreateRuleLabelResponse], error) {
	defOut, err := valueToJSON(req.Msg.DefaultOutput)
	if err != nil {
		return nil, api.NewRPCError(errs.NewValidationError("RULE_DEFAULT_OUTPUT_INVALID", "invalid default output", err))
	}
	out, err := h.cmd.CreateRuleLabel(ctx, domain.CreateRuleLabelInput{
		Key:            req.Msg.Key,
		Name:           req.Msg.Name,
		Description:    req.Msg.Description,
		ResultStrategy: req.Msg.ResultStrategy,
		DefaultOutput:  defOut,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msg, err := toRuleLabelMsg(out)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.CreateRuleLabelResponse{RuleLabel: msg})
}

func (h *Handler) UpdateRuleLabel(
	ctx context.Context,
	req *connect.Request[iamv1.UpdateRuleLabelRequest],
) (*connect.Response[iamv1.UpdateRuleLabelResponse], error) {
	defOut, err := valueToJSON(req.Msg.DefaultOutput)
	if err != nil {
		return nil, api.NewRPCError(errs.NewValidationError("RULE_DEFAULT_OUTPUT_INVALID", "invalid default output", err))
	}
	out, err := h.cmd.UpdateRuleLabel(ctx, domain.UpdateRuleLabelInput{
		ID:             req.Msg.Id,
		Name:           req.Msg.Name,
		Description:    req.Msg.Description,
		ResultStrategy: req.Msg.ResultStrategy,
		DefaultOutput:  defOut,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msg, err := toRuleLabelMsg(out)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.UpdateRuleLabelResponse{RuleLabel: msg})
}

func (h *Handler) DeleteRuleLabel(
	ctx context.Context,
	req *connect.Request[iamv1.DeleteRuleLabelRequest],
) (*connect.Response[iamv1.DeleteRuleLabelResponse], error) {
	if err := h.cmd.DeleteRuleLabel(ctx, req.Msg.Id); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.DeleteRuleLabelResponse{})
}

func (h *Handler) GetRuleLabel(
	ctx context.Context,
	req *connect.Request[iamv1.GetRuleLabelRequest],
) (*connect.Response[iamv1.GetRuleLabelResponse], error) {
	out, err := h.qry.GetRuleLabel(ctx, req.Msg.Id)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msg, err := toRuleLabelMsg(out)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.GetRuleLabelResponse{RuleLabel: msg})
}

func (h *Handler) ListRuleLabels(
	ctx context.Context,
	_ *connect.Request[iamv1.ListRuleLabelsRequest],
) (*connect.Response[iamv1.ListRuleLabelsResponse], error) {
	labels, err := h.qry.ListRuleLabels(ctx)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.RuleLabelMessage, len(labels))
	for i, l := range labels {
		msg, err := toRuleLabelMsg(&l)
		if err != nil {
			return nil, api.NewRPCError(err)
		}
		msgs[i] = msg
	}
	return api.ResOK(&iamv1.ListRuleLabelsResponse{RuleLabels: msgs})
}

// ── Rule RPCs ─────────────────────────────────────────────────────

func (h *Handler) CreateRule(
	ctx context.Context,
	req *connect.Request[iamv1.CreateRuleRequest],
) (*connect.Response[iamv1.CreateRuleResponse], error) {
	out, err := h.cmd.CreateRule(ctx, domain.CreateRuleInput{
		LabelID:       req.Msg.LabelId,
		TenantID:      tenantPtr(req.Msg.TenantId),
		Priority:      req.Msg.Priority,
		ConditionExpr: req.Msg.ConditionExpr,
		Condition:     protoToCondition(req.Msg.Clauses, req.Msg.ClauseLogic),
		OutputExpr:    req.Msg.OutputExpr,
		Enabled:       req.Msg.Enabled,
		Description:   req.Msg.Description,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msg, err := toRuleMsg(out)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.CreateRuleResponse{Rule: msg})
}

func (h *Handler) UpdateRule(
	ctx context.Context,
	req *connect.Request[iamv1.UpdateRuleRequest],
) (*connect.Response[iamv1.UpdateRuleResponse], error) {
	out, err := h.cmd.UpdateRule(ctx, domain.UpdateRuleInput{
		ID:            req.Msg.Id,
		TenantID:      tenantPtr(req.Msg.TenantId),
		Priority:      req.Msg.Priority,
		ConditionExpr: req.Msg.ConditionExpr,
		Condition:     protoToCondition(req.Msg.Clauses, req.Msg.ClauseLogic),
		OutputExpr:    req.Msg.OutputExpr,
		Enabled:       req.Msg.Enabled,
		Description:   req.Msg.Description,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msg, err := toRuleMsg(out)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.UpdateRuleResponse{Rule: msg})
}

func (h *Handler) DeleteRule(
	ctx context.Context,
	req *connect.Request[iamv1.DeleteRuleRequest],
) (*connect.Response[iamv1.DeleteRuleResponse], error) {
	if err := h.cmd.DeleteRule(ctx, req.Msg.Id); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.DeleteRuleResponse{})
}

func (h *Handler) ListRules(
	ctx context.Context,
	req *connect.Request[iamv1.ListRulesRequest],
) (*connect.Response[iamv1.ListRulesResponse], error) {
	rules, err := h.qry.ListRules(ctx, req.Msg.LabelId)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.RuleMessage, len(rules))
	for i, r := range rules {
		msg, err := toRuleMsg(&r)
		if err != nil {
			return nil, api.NewRPCError(err)
		}
		msgs[i] = msg
	}
	return api.ResOK(&iamv1.ListRulesResponse{Rules: msgs})
}

func (h *Handler) EvaluateLabel(
	ctx context.Context,
	req *connect.Request[iamv1.EvaluateLabelRequest],
) (*connect.Response[iamv1.EvaluateLabelResponse], error) {
	var facts map[string]any
	if req.Msg.Facts != nil {
		facts = req.Msg.Facts.AsMap()
	}
	res, err := h.qry.EvaluateLabel(ctx, domain.EvaluateInput{
		LabelKey: req.Msg.LabelKey,
		TenantID: req.Msg.TenantId,
		Facts:    facts,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	outVal, err := structpb.NewValue(res.Output)
	if err != nil {
		return nil, api.NewRPCError(errs.NewInternalError("RULE_OUTPUT_ENCODE_FAILED", "failed to encode rule output", err))
	}
	return api.ResOK(&iamv1.EvaluateLabelResponse{
		Matched: res.Matched,
		RuleId:  res.RuleID,
		Output:  outVal,
	})
}

// ── RuleLabelField RPCs ───────────────────────────────────────────

func (h *Handler) CreateRuleLabelField(
	ctx context.Context,
	req *connect.Request[iamv1.CreateRuleLabelFieldRequest],
) (*connect.Response[iamv1.CreateRuleLabelFieldResponse], error) {
	opts, err := valueToJSON(req.Msg.Options)
	if err != nil {
		return nil, api.NewRPCError(errs.NewValidationError("RULE_FIELD_OPTIONS_INVALID", "invalid field options", err))
	}
	out, err := h.cmd.CreateRuleLabelField(ctx, domain.CreateRuleLabelFieldInput{
		LabelID:   req.Msg.LabelId,
		Key:       req.Msg.Key,
		Name:      req.Msg.Name,
		FieldType: req.Msg.FieldType,
		Options:   opts,
		Required:  req.Msg.Required,
		SortOrder: req.Msg.SortOrder,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msg, err := toRuleLabelFieldMsg(out)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.CreateRuleLabelFieldResponse{Field: msg})
}

func (h *Handler) UpdateRuleLabelField(
	ctx context.Context,
	req *connect.Request[iamv1.UpdateRuleLabelFieldRequest],
) (*connect.Response[iamv1.UpdateRuleLabelFieldResponse], error) {
	opts, err := valueToJSON(req.Msg.Options)
	if err != nil {
		return nil, api.NewRPCError(errs.NewValidationError("RULE_FIELD_OPTIONS_INVALID", "invalid field options", err))
	}
	out, err := h.cmd.UpdateRuleLabelField(ctx, domain.UpdateRuleLabelFieldInput{
		ID:        req.Msg.Id,
		Name:      req.Msg.Name,
		FieldType: req.Msg.FieldType,
		Options:   opts,
		Required:  req.Msg.Required,
		SortOrder: req.Msg.SortOrder,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msg, err := toRuleLabelFieldMsg(out)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.UpdateRuleLabelFieldResponse{Field: msg})
}

func (h *Handler) DeleteRuleLabelField(
	ctx context.Context,
	req *connect.Request[iamv1.DeleteRuleLabelFieldRequest],
) (*connect.Response[iamv1.DeleteRuleLabelFieldResponse], error) {
	if err := h.cmd.DeleteRuleLabelField(ctx, req.Msg.Id); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&iamv1.DeleteRuleLabelFieldResponse{})
}

func (h *Handler) ListRuleLabelFields(
	ctx context.Context,
	req *connect.Request[iamv1.ListRuleLabelFieldsRequest],
) (*connect.Response[iamv1.ListRuleLabelFieldsResponse], error) {
	fields, err := h.qry.ListRuleLabelFields(ctx, req.Msg.LabelId)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*iamv1.RuleLabelFieldMessage, len(fields))
	for i, f := range fields {
		msg, err := toRuleLabelFieldMsg(&f)
		if err != nil {
			return nil, api.NewRPCError(err)
		}
		msgs[i] = msg
	}
	return api.ResOK(&iamv1.ListRuleLabelFieldsResponse{Fields: msgs})
}

// ListFieldOperators returns the valid operators per field type, derived from
// the domain's OperatorsByType source of truth, so the builder UI can render
// type-appropriate operator choices. Field types are returned in a stable order.
func (h *Handler) ListFieldOperators(
	_ context.Context,
	_ *connect.Request[iamv1.ListFieldOperatorsRequest],
) (*connect.Response[iamv1.ListFieldOperatorsResponse], error) {
	order := []domain.FieldType{
		domain.FieldTypeOrg,
		domain.FieldTypeNumber,
		domain.FieldTypeString,
		domain.FieldTypeBool,
		domain.FieldTypeSelect,
	}
	out := make([]*iamv1.FieldTypeOperators, 0, len(order))
	for _, ft := range order {
		ops := domain.OperatorsByType[ft]
		strs := make([]string, len(ops))
		for i, op := range ops {
			strs[i] = string(op)
		}
		out = append(out, &iamv1.FieldTypeOperators{
			FieldType: string(ft),
			Operators: strs,
		})
	}
	return api.ResOK(&iamv1.ListFieldOperatorsResponse{FieldOperators: out})
}
