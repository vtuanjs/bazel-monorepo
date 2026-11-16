package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// Handler implements wmsv1connect.ProductServiceHandler.
type Handler struct {
	cmd *usecase.Command
	qry *usecase.Query
}

// NewHandler constructs a product Handler.
func NewHandler(cmd *usecase.Command, qry *usecase.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

func (h *Handler) GetProduct(
	ctx context.Context,
	req *connect.Request[wmsv1.GetProductRequest],
) (*connect.Response[wmsv1.GetProductResponse], error) {
	out, err := h.qry.GetProduct(ctx, req.Msg.Id, cserver.OrgIDFromCtx(ctx))
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetProductResponse{Product: toProductMsg(out)})
}

func (h *Handler) ListProducts(
	ctx context.Context,
	req *connect.Request[wmsv1.ListProductsRequest],
) (*connect.Response[wmsv1.ListProductsResponse], error) {
	input := req.Msg.Input
	if input == nil {
		input = &wmsv1.ListInput{}
	}

	page := input.Page
	if page < 1 {
		page = 1
	}
	limit := input.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}

	var search *string
	if input.Search != "" {
		search = &input.Search
	}

	list, total, err := h.qry.ListProducts(ctx, domain.ListProductsInput{
		OrgID:  cserver.OrgIDFromCtx(ctx),
		Search: search,
		Limit:  limit,
		Offset: (page - 1) * limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.Product, len(list))
	for i := range list {
		msgs[i] = toProductMsg(&list[i])
	}
	return api.ResOK(&wmsv1.ListProductsResponse{
		Products: msgs,
		Total:    total,
	})
}

func (h *Handler) GetProductByDetail(
	ctx context.Context,
	req *connect.Request[wmsv1.GetProductByDetailRequest],
) (*connect.Response[wmsv1.GetProductByDetailResponse], error) {
	out, err := h.qry.GetProductByDetail(ctx, domain.GetProductByDetailInput{
		OrgID:   cserver.OrgIDFromCtx(ctx),
		SKU:     req.Msg.Sku,
		Barcode: req.Msg.Barcode,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetProductByDetailResponse{Product: toProductMsg(out)})
}

func (h *Handler) ExportProducts(
	ctx context.Context,
	_ *connect.Request[wmsv1.ExportProductsRequest],
) (*connect.Response[wmsv1.ExportProductsResponse], error) {
	return api.ResOK(&wmsv1.ExportProductsResponse{})
}

func toProductMsg(p *domain.ProductOutput) *wmsv1.Product {
	msg := &wmsv1.Product{
		Id:          p.ID,
		OrgId:       p.OrgID,
		Name:        p.Name,
		Code:        val.DerefStr(p.Code),
		Sku:         val.DerefStr(p.SKU),
		Barcode:     val.DerefStr(p.Barcode),
		ProductType: wmsv1.ProductType(wmsv1.ProductType_value[string(p.ProductType)]),
		StorageType: wmsv1.StorageType(wmsv1.StorageType_value[string(p.StorageType)]),
		Uom:         val.DerefStr(p.UOM),
		CreatedAt:   timestamppb.New(p.CreatedAt),
		UpdatedAt:   timestamppb.New(p.UpdatedAt),
	}
	if p.Weight != nil {
		msg.Weight = *p.Weight
	}
	if p.AdditionalUOMs != nil {
		msg.AdditionalUoms = *p.AdditionalUOMs
	}
	if p.ComboItems != nil {
		msg.ComboItems = *p.ComboItems
	}
	return msg
}

// ── ProductGroupService ───────────────────────────────────────────────────────

func (h *Handler) CreateProductGroup(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateProductGroupRequest],
) (*connect.Response[wmsv1.CreateProductGroupResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.CreateProductGroup(ctx, domain.CreateProductGroupInput{
		OrgID:  orgID,
		Name:   req.Msg.Name,
		Remark: req.Msg.Remark,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreateProductGroupResponse{ProductGroup: toProductGroupMsg(out)})
}

func (h *Handler) UpdateProductGroup(
	ctx context.Context,
	req *connect.Request[wmsv1.UpdateProductGroupRequest],
) (*connect.Response[wmsv1.UpdateProductGroupResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.UpdateProductGroup(ctx, domain.UpdateProductGroupInput{
		ID:      req.Msg.Id,
		OrgID:   orgID,
		Name:    req.Msg.Name,
		Remark:  req.Msg.Remark,
		Version: req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UpdateProductGroupResponse{ProductGroup: toProductGroupMsg(out)})
}

func (h *Handler) DeleteProductGroup(
	ctx context.Context,
	req *connect.Request[wmsv1.DeleteProductGroupRequest],
) (*connect.Response[wmsv1.DeleteProductGroupResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	if err := h.cmd.DeleteProductGroup(ctx, domain.DeleteProductGroupInput{
		ID:      req.Msg.Id,
		OrgID:   orgID,
		Version: req.Msg.Version,
	}); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.DeleteProductGroupResponse{Success: true})
}

func (h *Handler) GetProductGroup(
	ctx context.Context,
	req *connect.Request[wmsv1.GetProductGroupRequest],
) (*connect.Response[wmsv1.GetProductGroupResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.GetProductGroup(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetProductGroupResponse{ProductGroup: toProductGroupMsg(out)})
}

func (h *Handler) ListProductGroups(
	ctx context.Context,
	req *connect.Request[wmsv1.ListProductGroupsRequest],
) (*connect.Response[wmsv1.ListProductGroupsResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	input := req.Msg.Input
	var page, limit int32 = 1, 20
	if input != nil {
		if input.Page > 0 {
			page = input.Page
		}
		if input.Limit > 0 {
			limit = input.Limit
		}
	}
	offset := (page - 1) * limit

	list, total, err := h.qry.ListProductGroups(ctx, domain.ListProductGroupsInput{
		OrgID:  orgID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.ProductGroup, len(list))
	for i := range list {
		msgs[i] = toProductGroupMsg(&list[i])
	}
	return api.ResOK(&wmsv1.ListProductGroupsResponse{
		ProductGroups: msgs,
		Total:         total,
	})
}

func (h *Handler) ExportProductGroups(
	ctx context.Context,
	_ *connect.Request[wmsv1.ExportProductGroupsRequest],
) (*connect.Response[wmsv1.ExportProductGroupsResponse], error) {
	return api.ResOK(&wmsv1.ExportProductGroupsResponse{})
}

func toProductGroupMsg(pg *domain.ProductGroupOutput) *wmsv1.ProductGroup {
	if pg == nil {
		return nil
	}
	return &wmsv1.ProductGroup{
		Id:        pg.ID,
		OrgId:     pg.OrgID,
		Name:      pg.Name,
		Code:      pg.Code,
		Remark:    pg.Remark,
		CreatedAt: timestamppb.New(pg.CreatedAt),
		UpdatedAt: timestamppb.New(pg.UpdatedAt),
	}
}
