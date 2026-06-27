package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	attachmentsdomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

type Handler struct {
	cmd            domain.PartnerCommandPort
	qry            domain.PartnerQueryPort
	attachmentRepo attachmentsdomain.AttachmentRepository
	db             database.DB
}

func NewHandler(cmd domain.PartnerCommandPort, qry domain.PartnerQueryPort, attachmentRepo attachmentsdomain.AttachmentRepository, db database.DB) *Handler {
	return &Handler{cmd: cmd, qry: qry, attachmentRepo: attachmentRepo, db: db}
}

func (h *Handler) CreatePartner(
	ctx context.Context,
	req *connect.Request[wmsv1.CreatePartnerRequest],
) (*connect.Response[wmsv1.CreatePartnerResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.CreatePartner(ctx, domain.CreatePartnerInput{
		OrgID:       orgID,
		Name:        req.Msg.Name,
		PartnerType: fromProtoPartnerType(req.Msg.PartnerType),
		Phone:       nilIfEmpty(req.Msg.Phone),
		Email:       nilIfEmpty(req.Msg.Email),
		Address:     nilIfEmpty(req.Msg.Address),
		TaxCode:     nilIfEmpty(req.Msg.TaxCode),
		Remark:      nilIfEmpty(req.Msg.Remark),
		Attachments: fromProtoAttachments(req.Msg.Attachments),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreatePartnerResponse{Partner: toPartnerMsg(out, nil)})
}

func (h *Handler) UpdatePartner(
	ctx context.Context,
	req *connect.Request[wmsv1.UpdatePartnerRequest],
) (*connect.Response[wmsv1.UpdatePartnerResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.UpdatePartner(ctx, domain.UpdatePartnerInput{
		ID:          req.Msg.Id,
		OrgID:       orgID,
		Name:        req.Msg.Name,
		PartnerType: fromProtoPartnerType(req.Msg.PartnerType),
		Phone:       nilIfEmpty(req.Msg.Phone),
		Email:       nilIfEmpty(req.Msg.Email),
		Address:     nilIfEmpty(req.Msg.Address),
		TaxCode:     nilIfEmpty(req.Msg.TaxCode),
		Remark:      nilIfEmpty(req.Msg.Remark),
		Attachments: fromProtoAttachments(req.Msg.Attachments),
		Version:     req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UpdatePartnerResponse{Partner: toPartnerMsg(out, nil)})
}

func (h *Handler) DeletePartner(
	ctx context.Context,
	req *connect.Request[wmsv1.DeletePartnerRequest],
) (*connect.Response[wmsv1.DeletePartnerResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	if err := h.cmd.DeletePartner(ctx, domain.DeletePartnerInput{
		ID:      req.Msg.Id,
		OrgID:   orgID,
		Version: req.Msg.Version,
	}); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.DeletePartnerResponse{Success: true})
}

func (h *Handler) GetPartner(
	ctx context.Context,
	req *connect.Request[wmsv1.GetPartnerRequest],
) (*connect.Response[wmsv1.GetPartnerResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.GetPartner(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	attachments, err := h.attachmentRepo.ListAttachments(ctx, h.db, orgID, req.Msg.Id, "PARTNER")
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	return api.ResOK(&wmsv1.GetPartnerResponse{Partner: toPartnerMsg(out, attachments)})
}

func (h *Handler) ListPartners(
	ctx context.Context,
	req *connect.Request[wmsv1.ListPartnersRequest],
) (*connect.Response[wmsv1.ListPartnersResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	var page, limit int32 = 1, 20
	if input := req.Msg.Input; input != nil {
		if input.Page > 0 {
			page = input.Page
		}
		if input.Limit > 0 {
			limit = input.Limit
		}
	}
	offset := (page - 1) * limit

	list, total, err := h.qry.ListPartners(ctx, domain.ListPartnersInput{
		OrgID:  orgID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.Partner, len(list))
	for i := range list {
		msgs[i] = toPartnerMsg(&list[i], nil)
	}
	return api.ResOK(&wmsv1.ListPartnersResponse{
		Partners: msgs,
		Total:    total,
	})
}

func (h *Handler) ExportPartners(
	ctx context.Context,
	_ *connect.Request[wmsv1.ExportPartnersRequest],
) (*connect.Response[wmsv1.ExportPartnersResponse], error) {
	return api.ResOK(&wmsv1.ExportPartnersResponse{})
}

// --- helpers ---

func toPartnerMsg(p *domain.PartnerOutput, attachments []attachmentsdomain.Attachment) *wmsv1.Partner {
	if p == nil {
		return nil
	}
	msg := &wmsv1.Partner{
		Id:          p.ID,
		OrgId:       p.OrgID,
		Name:        p.Name,
		Code:        p.Code,
		PartnerType: toProtoPartnerType(p.PartnerType),
		Phone:       p.Phone,
		Email:       p.Email,
		Address:     p.Address,
		TaxCode:     p.TaxCode,
		Remark:      p.Remark,
		CreatedAt:   timestamppb.New(p.CreatedAt),
		UpdatedAt:   timestamppb.New(p.UpdatedAt),
	}
	if len(attachments) > 0 {
		msg.Attachments = toProtoAttachments(attachments)
	}
	return msg
}

func toProtoPartnerType(pt domain.PartnerType) wmsv1.PartnerType {
	switch pt {
	case domain.PartnerTypeCustomer:
		return wmsv1.PartnerType_PARTNER_TYPE_CUSTOMER
	case domain.PartnerTypeSupplier:
		return wmsv1.PartnerType_PARTNER_TYPE_SUPPLIER
	case domain.PartnerTypeBoth:
		return wmsv1.PartnerType_PARTNER_TYPE_BOTH
	default:
		return wmsv1.PartnerType_PARTNER_TYPE_UNSPECIFIED
	}
}

func fromProtoPartnerType(pt wmsv1.PartnerType) domain.PartnerType {
	switch pt {
	case wmsv1.PartnerType_PARTNER_TYPE_CUSTOMER:
		return domain.PartnerTypeCustomer
	case wmsv1.PartnerType_PARTNER_TYPE_SUPPLIER:
		return domain.PartnerTypeSupplier
	case wmsv1.PartnerType_PARTNER_TYPE_BOTH:
		return domain.PartnerTypeBoth
	default:
		return domain.PartnerTypeBoth
	}
}

func fromProtoAttachments(items []*wmsv1.Attachment) []domain.AttachmentItemInput {
	if len(items) == 0 {
		return nil
	}
	out := make([]domain.AttachmentItemInput, len(items))
	for i, a := range items {
		item := domain.AttachmentItemInput{
			URL:  a.Url,
			Name: a.Name,
		}
		if a.Type != "" {
			item.FileType = &a.Type
		}
		if a.Size > 0 {
			item.Size = &a.Size
		}
		out[i] = item
	}
	return out
}

func toProtoAttachments(items []attachmentsdomain.Attachment) []*wmsv1.Attachment {
	out := make([]*wmsv1.Attachment, len(items))
	for i, a := range items {
		att := &wmsv1.Attachment{
			Url:  a.URL,
			Name: a.Name,
		}
		if a.FileType != nil {
			att.Type = *a.FileType
		}
		if a.Size != nil {
			att.Size = *a.Size
		}
		out[i] = att
	}
	return out
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
