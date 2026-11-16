package transport

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/usecase"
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

func (h *Handler) CreateAdjustRequest(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateAdjustRequestRequest],
) (*connect.Response[wmsv1.CreateAdjustRequestResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.CreateAdjustRequest(ctx, domain.CreateAdjustRequestInput{
		OrgID:  orgID,
		Remark: optStr(req.Msg.Remark),
		Items:  fromItemInputs(req.Msg.Items),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreateAdjustRequestResponse{AdjustRequest: toProto(out)})
}

func (h *Handler) GetAdjustRequest(
	ctx context.Context,
	req *connect.Request[wmsv1.GetAdjustRequestRequest],
) (*connect.Response[wmsv1.GetAdjustRequestResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.GetAdjustRequest(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetAdjustRequestResponse{AdjustRequest: toProto(out)})
}

func (h *Handler) ListAdjustRequests(
	ctx context.Context,
	req *connect.Request[wmsv1.ListAdjustRequestsRequest],
) (*connect.Response[wmsv1.ListAdjustRequestsResponse], error) {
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

	list, total, err := h.qry.ListAdjustRequests(ctx, domain.ListAdjustRequestsInput{
		OrgID:  orgID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.AdjustRequest, len(list))
	for i := range list {
		msgs[i] = toProto(&list[i])
	}
	return api.ResOK(&wmsv1.ListAdjustRequestsResponse{
		AdjustRequests: msgs,
		Total:          total,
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

func fromItemInputs(items []*wmsv1.AdjustRequestItemInput) []domain.CreateAdjustRequestItemInput {
	out := make([]domain.CreateAdjustRequestItemInput, len(items))
	for i, it := range items {
		out[i] = domain.CreateAdjustRequestItemInput{
			Code:             it.Code,
			Name:             optStr(it.Name),
			SKU:              optStr(it.Sku),
			PackageHU:        it.PackageHu,
			Location:         it.Location,
			SystemQuantity:   optDecimal(it.SystemQuantity),
			CBM:              optDecimal(it.Cbm),
			AdjustType:       domain.EAdjustType(it.AdjustType),
			AdjustQuantity:   decimal.NewFromFloat(it.AdjustQuantity),
			FinalQuantity:    optDecimal(it.FinalQuantity),
			Reason:           domain.EAdjustReason(it.Reason),
			Remark:           optStr(it.Remark),
			AdjustExpiryDate: protoToTime(it.AdjustExpiryDate),
			InventoryID:      it.InventoryId,
		}
	}
	return out
}

func toProto(ar *domain.AdjustRequestOutput) *wmsv1.AdjustRequest {
	if ar == nil {
		return nil
	}
	items := make([]*wmsv1.AdjustRequestItem, len(ar.Items))
	for i := range ar.Items {
		items[i] = toItemProto(&ar.Items[i])
	}
	return &wmsv1.AdjustRequest{
		Id:        ar.ID,
		OrgId:     ar.OrgID,
		Code:      ar.Code,
		Remark:    ar.Remark,
		Items:     items,
		CreatedAt: timestamppb.New(ar.CreatedAt),
		UpdatedAt: timestamppb.New(ar.UpdatedAt),
	}
}

func toItemProto(it *domain.AdjustRequestItemOutput) *wmsv1.AdjustRequestItem {
	msg := &wmsv1.AdjustRequestItem{
		Id:              it.ID,
		OrgId:           it.OrgID,
		AdjustRequestId: it.AdjustRequestID,
		Seq:             it.Seq,
		Code:            it.Code,
		Name:            it.Name,
		Sku:             it.SKU,
		PackageHu:       it.PackageHU,
		Location:        it.Location,
		SystemQuantity:  it.SystemQuantity,
		Cbm:             it.CBM,
		AdjustType:      it.AdjustType,
		AdjustQuantity:  it.AdjustQuantity,
		FinalQuantity:   it.FinalQuantity,
		Reason:          it.Reason,
		Remark:          it.Remark,
		InventoryId:     it.InventoryID,
	}
	if it.AdjustExpiryDate != nil {
		msg.AdjustExpiryDate = timestamppb.New(*it.AdjustExpiryDate)
	}
	return msg
}
