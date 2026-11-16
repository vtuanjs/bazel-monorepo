package transport

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

type Handler struct {
	cmd *usecase.Command
	qry *usecase.Query
}

func NewHandler(cmd *usecase.Command, qry *usecase.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

func (h *Handler) CreateTransferRequest(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateTransferRequestRequest],
) (*connect.Response[wmsv1.CreateTransferRequestResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.CreateTransferRequest(ctx, domain.CreateTransferRequestInput{
		OrgID:  orgID,
		Remark: optStr(req.Msg.Remark),
		Items:  fromItemInputs(req.Msg.Items),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreateTransferRequestResponse{TransferRequest: toProto(out)})
}

func (h *Handler) GetTransferRequest(
	ctx context.Context,
	req *connect.Request[wmsv1.GetTransferRequestRequest],
) (*connect.Response[wmsv1.GetTransferRequestResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.GetTransferRequest(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetTransferRequestResponse{TransferRequest: toProto(out)})
}

func (h *Handler) ListTransferRequests(
	ctx context.Context,
	req *connect.Request[wmsv1.ListTransferRequestsRequest],
) (*connect.Response[wmsv1.ListTransferRequestsResponse], error) {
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

	list, total, err := h.qry.ListTransferRequests(ctx, domain.ListTransferRequestsInput{
		OrgID:  orgID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.TransferRequest, len(list))
	for i := range list {
		msgs[i] = toProto(&list[i])
	}
	return api.ResOK(&wmsv1.ListTransferRequestsResponse{
		TransferRequests: msgs,
		Total:            total,
	})
}

func optStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func optDecimal(v float64) *decimal.Decimal {
	if v == 0 {
		return nil
	}
	d := decimal.NewFromFloat(v)
	return &d
}

// protoToTime converts a proto Timestamp pointer to a Go *time.Time.
func protoToTime(ts *timestamppb.Timestamp) *time.Time {
	if ts == nil {
		return nil
	}
	t := ts.AsTime()
	return &t
}

func fromItemInputs(items []*wmsv1.TransferRequestItemInput) []domain.CreateTransferRequestItemInput {
	out := make([]domain.CreateTransferRequestItemInput, len(items))
	for i, it := range items {
		out[i] = domain.CreateTransferRequestItemInput{
			ItemCode:     optStr(it.ItemCode),
			Name:         optStr(it.Name),
			SKU:          optStr(it.Sku),
			UOM:          it.Uom,
			PackageHU:    it.PackageHu,
			Quantity:     optDecimal(it.Quantity),
			FromLocation: it.FromLocation,
			ToLocation:   it.ToLocation,
			InventoryID:  it.InventoryId,
			Data:         optStr(it.DataJson),
		}
	}
	return out
}

func toProto(tr *domain.TransferRequestOutput) *wmsv1.TransferRequest {
	if tr == nil {
		return nil
	}
	items := make([]*wmsv1.TransferRequestItem, len(tr.Items))
	for i := range tr.Items {
		items[i] = toItemProto(&tr.Items[i])
	}
	return &wmsv1.TransferRequest{
		Id:        tr.ID,
		OrgId:     tr.OrgID,
		Code:      tr.Code,
		Remark:    tr.Remark,
		Items:     items,
		CreatedAt: timestamppb.New(tr.CreatedAt),
		UpdatedAt: timestamppb.New(tr.UpdatedAt),
	}
}

func toItemProto(it *domain.TransferRequestItemOutput) *wmsv1.TransferRequestItem {
	return &wmsv1.TransferRequestItem{
		Id:                it.ID,
		OrgId:             it.OrgID,
		TransferRequestId: it.TransferRequestID,
		Seq:               it.Seq,
		ItemCode:          it.ItemCode,
		Name:              it.Name,
		Sku:               it.SKU,
		Uom:               it.UOM,
		PackageHu:         it.PackageHU,
		Quantity:          it.Quantity,
		FromLocation:      it.FromLocation,
		ToLocation:        it.ToLocation,
		InventoryId:       it.InventoryID,
		DataJson:          it.Data,
	}
}
