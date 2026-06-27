package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	productdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// Handler implements wmsv1connect.ProductServiceHandler.
type Handler struct {
	db  database.DB
	q   productdb.Querier
	cmd domain.ProductGroupCommandPort
	qry domain.ProductGroupQueryPort
}

// NewHandler constructs a product Handler.
func NewHandler(db database.DB, cmd domain.ProductGroupCommandPort, qry domain.ProductGroupQueryPort) *Handler {
	return &Handler{db: db, q: productdb.New(), cmd: cmd, qry: qry}
}

func (h *Handler) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return h.db
}

func (h *Handler) GetProduct(
	ctx context.Context,
	req *connect.Request[wmsv1.GetProductRequest],
) (*connect.Response[wmsv1.GetProductResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	row, err := h.q.GetProductByID(ctx, h.getDB(ctx), productdb.GetProductByIDParams{
		ID:    req.Msg.Id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	if row == nil {
		return nil, api.NewRPCError(errs.NewNotFoundError("PRODUCT_NOT_FOUND", "product not found", nil))
	}
	return api.ResOK(&wmsv1.GetProductResponse{Product: toProductMsg(row)})
}

func (h *Handler) ListProducts(
	ctx context.Context,
	req *connect.Request[wmsv1.ListProductsRequest],
) (*connect.Response[wmsv1.ListProductsResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	input := req.Msg.Input
	if input == nil {
		input = &wmsv1.ListInput{}
	}

	page := int(input.Page)
	if page < 1 {
		page = 1
	}
	limit := int(input.Limit)
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	var search *string
	if input.Search != "" {
		search = &input.Search
	}

	db := h.getDB(ctx)
	rows, err := h.q.ListProducts(ctx, db, productdb.ListProductsParams{
		OrgID:  orgID,
		Search: search,
		Lmt:    int32(limit),
		Off:    int32(offset),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	count, err := h.q.CountProducts(ctx, db, productdb.CountProductsParams{
		OrgID:  orgID,
		Search: search,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.Product, len(rows))
	for i, row := range rows {
		msgs[i] = toProductMsg(&row)
	}

	return api.ResOK(&wmsv1.ListProductsResponse{
		Products: msgs,
		Total:    int32(count),
	})
}

func (h *Handler) GetProductByDetail(
	ctx context.Context,
	req *connect.Request[wmsv1.GetProductByDetailRequest],
) (*connect.Response[wmsv1.GetProductByDetailResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	db := h.getDB(ctx)

	// Use ListProducts with a broad limit and filter client-side for exact sku/barcode match.
	// A dedicated query will be added in a later iteration.
	rows, err := h.q.ListProducts(ctx, db, productdb.ListProductsParams{
		OrgID: orgID,
		Lmt:   100,
		Off:   0,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	for i := range rows {
		row := &rows[i]
		if req.Msg.Sku != "" && row.Sku != nil && *row.Sku == req.Msg.Sku {
			return api.ResOK(&wmsv1.GetProductByDetailResponse{Product: toProductMsg(row)})
		}
		if req.Msg.Barcode != "" && row.Barcode != nil && *row.Barcode == req.Msg.Barcode {
			return api.ResOK(&wmsv1.GetProductByDetailResponse{Product: toProductMsg(row)})
		}
	}

	return nil, api.NewRPCError(errs.NewNotFoundError("PRODUCT_NOT_FOUND", "product not found", nil))
}

func (h *Handler) ExportProducts(
	ctx context.Context,
	_ *connect.Request[wmsv1.ExportProductsRequest],
) (*connect.Response[wmsv1.ExportProductsResponse], error) {
	return api.ResOK(&wmsv1.ExportProductsResponse{})
}

func toProductMsg(row *productdb.Product) *wmsv1.Product {
	p := &wmsv1.Product{
		Id:          row.ID,
		OrgId:       row.OrgID,
		Name:        row.Name,
		ProductType: wmsv1.ProductType(wmsv1.ProductType_value[string(row.ProductType)]),
		StorageType: wmsv1.StorageType(wmsv1.StorageType_value[string(row.StorageType)]),
		CreatedAt:   timestamppb.New(row.CreatedAt),
		UpdatedAt:   timestamppb.New(row.UpdatedAt),
	}
	if row.Code != nil {
		p.Code = *row.Code
	}
	if row.Sku != nil {
		p.Sku = *row.Sku
	}
	if row.Barcode != nil {
		p.Barcode = *row.Barcode
	}
	if row.Uom != nil {
		p.Uom = *row.Uom
	}
	if row.Weight != nil {
		p.Weight = *row.Weight
	}
	if row.AdditionalUoms != nil {
		p.AdditionalUoms = *row.AdditionalUoms
	}
	if row.ComboItems != nil {
		p.ComboItems = *row.ComboItems
	}
	return p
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
