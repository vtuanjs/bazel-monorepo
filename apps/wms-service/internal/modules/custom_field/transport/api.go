package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// Handler serves CustomFieldService.
type Handler struct {
	cmd domain.CustomFieldCommandPort
	qry domain.CustomFieldQueryPort
}

func NewHandler(cmd domain.CustomFieldCommandPort, qry domain.CustomFieldQueryPort) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

func (h *Handler) CreateCustomField(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateCustomFieldRequest],
) (*connect.Response[wmsv1.CreateCustomFieldResponse], error) {
	out, err := h.cmd.CreateCustomField(ctx, domain.CreateCustomFieldInput{
		OrgID:     cserver.OrgIDFromCtx(ctx),
		Name:      req.Msg.Name,
		Type:      domain.FieldType(req.Msg.Type),
		ExtraData: optionalBytes(req.Msg.ExtraData),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreateCustomFieldResponse{CustomField: toCustomFieldProto(out)})
}

func (h *Handler) UpdateCustomField(
	ctx context.Context,
	req *connect.Request[wmsv1.UpdateCustomFieldRequest],
) (*connect.Response[wmsv1.UpdateCustomFieldResponse], error) {
	out, err := h.cmd.UpdateCustomField(ctx, domain.UpdateCustomFieldInput{
		ID:        req.Msg.Id,
		OrgID:     cserver.OrgIDFromCtx(ctx),
		ExtraData: optionalBytes(req.Msg.ExtraData),
		Version:   req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UpdateCustomFieldResponse{CustomField: toCustomFieldProto(out)})
}

func (h *Handler) DeleteCustomField(
	ctx context.Context,
	req *connect.Request[wmsv1.DeleteCustomFieldRequest],
) (*connect.Response[wmsv1.DeleteCustomFieldResponse], error) {
	if err := h.cmd.DeleteCustomField(ctx, domain.DeleteCustomFieldInput{
		ID:      req.Msg.Id,
		OrgID:   cserver.OrgIDFromCtx(ctx),
		Version: req.Msg.Version,
	}); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.DeleteCustomFieldResponse{Success: true})
}

func (h *Handler) GetCustomField(
	ctx context.Context,
	req *connect.Request[wmsv1.GetCustomFieldRequest],
) (*connect.Response[wmsv1.GetCustomFieldResponse], error) {
	out, err := h.qry.GetCustomField(ctx, req.Msg.Id, cserver.OrgIDFromCtx(ctx))
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetCustomFieldResponse{CustomField: toCustomFieldProto(out)})
}

func (h *Handler) ListCustomFields(
	ctx context.Context,
	req *connect.Request[wmsv1.ListCustomFieldsRequest],
) (*connect.Response[wmsv1.ListCustomFieldsResponse], error) {
	search, page, limit := listInput(req.Msg.Input)

	list, total, err := h.qry.ListCustomFields(ctx, domain.ListCustomFieldsInput{
		OrgID:  cserver.OrgIDFromCtx(ctx),
		Search: search,
		Type:   filterFieldType(req.Msg.Filter),
		Limit:  limit,
		Offset: (page - 1) * limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.ListCustomFieldsResponse{
		CustomFields: toCustomFieldProtos(list),
		Total:        total,
	})
}

func (h *Handler) AllCustomFields(
	ctx context.Context,
	req *connect.Request[wmsv1.AllCustomFieldsRequest],
) (*connect.Response[wmsv1.AllCustomFieldsResponse], error) {
	list, err := h.qry.AllCustomFields(ctx, domain.AllCustomFieldsInput{
		OrgID:  cserver.OrgIDFromCtx(ctx),
		Search: req.Msg.Search,
		Type:   filterFieldType(req.Msg.Filter),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.AllCustomFieldsResponse{CustomFields: toCustomFieldProtos(list)})
}

func (h *Handler) AllUnmappedCustomFields(
	ctx context.Context,
	req *connect.Request[wmsv1.AllUnmappedCustomFieldsRequest],
) (*connect.Response[wmsv1.AllUnmappedCustomFieldsResponse], error) {
	list, err := h.qry.AllUnmappedCustomFields(ctx, domain.AllUnmappedCustomFieldsInput{
		OrgID:       cserver.OrgIDFromCtx(ctx),
		Entity:      domain.Entity(req.Msg.Entity),
		MappingType: domain.MappingType(req.Msg.MappingType),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.AllUnmappedCustomFieldsResponse{CustomFields: toCustomFieldProtos(list)})
}

func (h *Handler) UniqueCustomField(
	ctx context.Context,
	req *connect.Request[wmsv1.UniqueCustomFieldRequest],
) (*connect.Response[wmsv1.UniqueCustomFieldResponse], error) {
	unique, err := h.qry.UniqueCustomField(ctx, domain.UniqueCustomFieldInput{
		OrgID: cserver.OrgIDFromCtx(ctx),
		Name:  req.Msg.Name,
		Type:  domain.FieldType(req.Msg.Type),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UniqueCustomFieldResponse{Unique: unique})
}

// MappingHandler serves CustomFieldMappingService.
type MappingHandler struct {
	cmd domain.CustomFieldMappingCommandPort
	qry domain.CustomFieldMappingQueryPort
}

func NewMappingHandler(cmd domain.CustomFieldMappingCommandPort, qry domain.CustomFieldMappingQueryPort) *MappingHandler {
	return &MappingHandler{cmd: cmd, qry: qry}
}

func (h *MappingHandler) CreateCustomFieldMapping(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateCustomFieldMappingRequest],
) (*connect.Response[wmsv1.CreateCustomFieldMappingResponse], error) {
	out, err := h.cmd.CreateCustomFieldMapping(ctx, domain.CreateCustomFieldMappingInput{
		OrgID:         cserver.OrgIDFromCtx(ctx),
		Entity:        domain.Entity(req.Msg.Entity),
		Type:          domain.MappingType(req.Msg.Type),
		CustomFieldID: req.Msg.CustomFieldId,
		DisplayRules: domain.DisplayRules{
			DisplayName:           req.Msg.DisplayName,
			DisplayOnWeb:          req.Msg.DisplayOnWeb,
			DisplayOnMobile:       req.Msg.DisplayOnMobile,
			IsAllowMobileModified: req.Msg.IsAllowMobileModified,
			IsDisplayOnDocument:   req.Msg.IsDisplayOnDocument,
			Required:              req.Msg.Required,
		},
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreateCustomFieldMappingResponse{CustomFieldMapping: toMappingProto(out)})
}

func (h *MappingHandler) UpdateCustomFieldMapping(
	ctx context.Context,
	req *connect.Request[wmsv1.UpdateCustomFieldMappingRequest],
) (*connect.Response[wmsv1.UpdateCustomFieldMappingResponse], error) {
	out, err := h.cmd.UpdateCustomFieldMapping(ctx, domain.UpdateCustomFieldMappingInput{
		ID:    req.Msg.Id,
		OrgID: cserver.OrgIDFromCtx(ctx),
		DisplayRules: domain.DisplayRules{
			DisplayName:           req.Msg.DisplayName,
			DisplayOnWeb:          req.Msg.DisplayOnWeb,
			DisplayOnMobile:       req.Msg.DisplayOnMobile,
			IsAllowMobileModified: req.Msg.IsAllowMobileModified,
			IsDisplayOnDocument:   req.Msg.IsDisplayOnDocument,
			Required:              req.Msg.Required,
		},
		Version: req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UpdateCustomFieldMappingResponse{CustomFieldMapping: toMappingProto(out)})
}

func (h *MappingHandler) DeleteCustomFieldMapping(
	ctx context.Context,
	req *connect.Request[wmsv1.DeleteCustomFieldMappingRequest],
) (*connect.Response[wmsv1.DeleteCustomFieldMappingResponse], error) {
	if err := h.cmd.DeleteCustomFieldMapping(ctx, domain.DeleteCustomFieldMappingInput{
		ID:      req.Msg.Id,
		OrgID:   cserver.OrgIDFromCtx(ctx),
		Version: req.Msg.Version,
	}); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.DeleteCustomFieldMappingResponse{Success: true})
}

func (h *MappingHandler) ResortCustomFieldMapping(
	ctx context.Context,
	req *connect.Request[wmsv1.ResortCustomFieldMappingRequest],
) (*connect.Response[wmsv1.ResortCustomFieldMappingResponse], error) {
	out, err := h.cmd.ResortCustomFieldMapping(ctx, domain.ResortCustomFieldMappingInput{
		ID:    req.Msg.Id,
		OrgID: cserver.OrgIDFromCtx(ctx),
		Next:  req.Msg.Next,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.ResortCustomFieldMappingResponse{CustomFieldMapping: toMappingProto(out)})
}

func (h *MappingHandler) GetCustomFieldMapping(
	ctx context.Context,
	req *connect.Request[wmsv1.GetCustomFieldMappingRequest],
) (*connect.Response[wmsv1.GetCustomFieldMappingResponse], error) {
	out, err := h.qry.GetCustomFieldMapping(ctx, req.Msg.Id, cserver.OrgIDFromCtx(ctx))
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetCustomFieldMappingResponse{CustomFieldMapping: toMappingProto(out)})
}

func (h *MappingHandler) AllCustomFieldMappings(
	ctx context.Context,
	req *connect.Request[wmsv1.AllCustomFieldMappingsRequest],
) (*connect.Response[wmsv1.AllCustomFieldMappingsResponse], error) {
	entity, mappingType := mappingFilter(req.Msg.Filter)
	list, err := h.qry.AllCustomFieldMappings(ctx, domain.AllCustomFieldMappingsInput{
		OrgID:  cserver.OrgIDFromCtx(ctx),
		Entity: entity,
		Type:   mappingType,
		Search: req.Msg.Search,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.AllCustomFieldMappingsResponse{CustomFieldMappings: toMappingProtos(list)})
}

func (h *MappingHandler) MobileAllCustomFieldMappings(
	ctx context.Context,
	req *connect.Request[wmsv1.MobileAllCustomFieldMappingsRequest],
) (*connect.Response[wmsv1.MobileAllCustomFieldMappingsResponse], error) {
	entity, mappingType := mappingFilter(req.Msg.Filter)
	list, err := h.qry.AllCustomFieldMappings(ctx, domain.AllCustomFieldMappingsInput{
		OrgID:      cserver.OrgIDFromCtx(ctx),
		Entity:     entity,
		Type:       mappingType,
		MobileOnly: true,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.MobileAllCustomFieldMappingsResponse{CustomFieldMappings: toMappingProtos(list)})
}

func listInput(input *wmsv1.ListInput) (search string, page, limit int32) {
	page, limit = 1, 20
	if input == nil {
		return search, page, limit
	}
	search = input.Search
	if input.Page > 0 {
		page = input.Page
	}
	if input.Limit > 0 {
		limit = input.Limit
	}
	return search, page, limit
}

func filterFieldType(f *wmsv1.CustomFieldFilter) *domain.FieldType {
	if f == nil || f.Type == "" {
		return nil
	}
	t := domain.FieldType(f.Type)
	return &t
}

func mappingFilter(f *wmsv1.CustomFieldMappingFilter) (domain.Entity, *domain.MappingType) {
	if f == nil {
		return "", nil
	}
	if f.Type == "" {
		return domain.Entity(f.Entity), nil
	}
	t := domain.MappingType(f.Type)
	return domain.Entity(f.Entity), &t
}

func optionalBytes(b []byte) *[]byte {
	if len(b) == 0 {
		return nil
	}
	return &b
}

func toCustomFieldProto(f *domain.CustomFieldOutput) *wmsv1.CustomField {
	if f == nil {
		return nil
	}
	return &wmsv1.CustomField{
		Id:        f.ID,
		OrgId:     f.OrgID,
		Name:      f.Name,
		Type:      f.Type,
		ExtraData: f.ExtraData,
		CreatedAt: timestamppb.New(f.CreatedAt),
		UpdatedAt: timestamppb.New(f.UpdatedAt),
		Version:   f.Version,
	}
}

func toCustomFieldProtos(list []domain.CustomFieldOutput) []*wmsv1.CustomField {
	msgs := make([]*wmsv1.CustomField, len(list))
	for i := range list {
		msgs[i] = toCustomFieldProto(&list[i])
	}
	return msgs
}

func toMappingProto(m *domain.CustomFieldMappingOutput) *wmsv1.CustomFieldMapping {
	if m == nil {
		return nil
	}
	return &wmsv1.CustomFieldMapping{
		Id:                    m.ID,
		OrgId:                 m.OrgID,
		Entity:                m.Entity,
		Type:                  m.Type,
		CustomFieldId:         m.CustomFieldID,
		CustomFieldName:       m.CustomFieldName,
		CustomFieldType:       m.CustomFieldType,
		CustomFieldExtraData:  m.CustomFieldExtraData,
		DisplayName:           m.DisplayName,
		DisplayOnWeb:          m.DisplayOnWeb,
		DisplayOnMobile:       m.DisplayOnMobile,
		IsAllowMobileModified: m.IsAllowMobileModified,
		IsDisplayOnDocument:   m.IsDisplayOnDocument,
		Required:              m.Required,
		IsHead:                m.IsHead,
		Next:                  m.Next,
		CreatedAt:             timestamppb.New(m.CreatedAt),
		UpdatedAt:             timestamppb.New(m.UpdatedAt),
		Version:               m.Version,
	}
}

func toMappingProtos(list []domain.CustomFieldMappingOutput) []*wmsv1.CustomFieldMapping {
	msgs := make([]*wmsv1.CustomFieldMapping, len(list))
	for i := range list {
		msgs[i] = toMappingProto(&list[i])
	}
	return msgs
}
