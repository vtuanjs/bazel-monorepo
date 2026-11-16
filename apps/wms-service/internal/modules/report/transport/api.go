package transport

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// Handler serves ReportService. Read-only: every RPC (except the Export
// stubs) delegates straight to the query layer over inventories /
// inventory_trans — there is no command port for this module.
type Handler struct {
	qry *usecase.Query
}

func NewHandler(qry *usecase.Query) *Handler {
	return &Handler{qry: qry}
}

func (h *Handler) OnHand(
	ctx context.Context,
	req *connect.Request[wmsv1.OnHandRequest],
) (*connect.Response[wmsv1.OnHandResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	f := filterFromProto(req.Msg.Filter, orgID)

	rows, total, err := h.qry.OnHand(ctx, f)
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.OnHandRow, len(rows))
	for i := range rows {
		msgs[i] = onHandToProto(&rows[i])
	}
	return api.ResOK(&wmsv1.OnHandResponse{Rows: msgs, Total: total})
}

func (h *Handler) OnHandExport(
	_ context.Context,
	_ *connect.Request[wmsv1.OnHandExportRequest],
) (*connect.Response[wmsv1.OnHandExportResponse], error) {
	return api.ResOK(&wmsv1.OnHandExportResponse{})
}

func (h *Handler) Summary(
	ctx context.Context,
	req *connect.Request[wmsv1.SummaryRequest],
) (*connect.Response[wmsv1.SummaryResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	f := filterFromProto(req.Msg.Filter, orgID)

	rows, err := h.qry.Summary(ctx, f)
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.SummaryRow, len(rows))
	for i := range rows {
		msgs[i] = summaryToProto(&rows[i])
	}
	return api.ResOK(&wmsv1.SummaryResponse{Rows: msgs})
}

func (h *Handler) SummaryExport(
	_ context.Context,
	_ *connect.Request[wmsv1.SummaryExportRequest],
) (*connect.Response[wmsv1.SummaryExportResponse], error) {
	return api.ResOK(&wmsv1.SummaryExportResponse{})
}

func (h *Handler) Transaction(
	ctx context.Context,
	req *connect.Request[wmsv1.TransactionRequest],
) (*connect.Response[wmsv1.TransactionResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	f := filterFromProto(req.Msg.Filter, orgID)
	f.Type = optStr(req.Msg.Type)

	rows, total, err := h.qry.Transaction(ctx, f)
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.TransactionRow, len(rows))
	for i := range rows {
		msgs[i] = transactionToProto(&rows[i])
	}
	return api.ResOK(&wmsv1.TransactionResponse{Rows: msgs, Total: total})
}

func (h *Handler) ExpiryDate(
	ctx context.Context,
	req *connect.Request[wmsv1.ExpiryDateRequest],
) (*connect.Response[wmsv1.ExpiryDateResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	f := filterFromProto(req.Msg.Filter, orgID)

	rows, total, err := h.qry.ExpiryDate(ctx, f)
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.ExpiryDateRow, len(rows))
	for i := range rows {
		msgs[i] = expiryDateToProto(&rows[i])
	}
	return api.ResOK(&wmsv1.ExpiryDateResponse{Rows: msgs, Total: total})
}

func (h *Handler) ExpiryDateExport(
	_ context.Context,
	_ *connect.Request[wmsv1.ExpiryDateExportRequest],
) (*connect.Response[wmsv1.ExpiryDateExportResponse], error) {
	return api.ResOK(&wmsv1.ExpiryDateExportResponse{})
}

func (h *Handler) ItemHistory(
	ctx context.Context,
	req *connect.Request[wmsv1.ItemHistoryRequest],
) (*connect.Response[wmsv1.ItemHistoryResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	f := filterFromProto(req.Msg.Filter, orgID)
	f.ItemCode = optStr(req.Msg.ItemCode)

	rows, total, err := h.qry.ItemHistory(ctx, f)
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.TransactionRow, len(rows))
	for i := range rows {
		msgs[i] = transactionToProto(&rows[i])
	}
	return api.ResOK(&wmsv1.ItemHistoryResponse{Rows: msgs, Total: total})
}

func (h *Handler) ItemHistoryExport(
	_ context.Context,
	_ *connect.Request[wmsv1.ItemHistoryExportRequest],
) (*connect.Response[wmsv1.ItemHistoryExportResponse], error) {
	return api.ResOK(&wmsv1.ItemHistoryExportResponse{})
}

func (h *Handler) StockInOut(
	ctx context.Context,
	req *connect.Request[wmsv1.StockInOutRequest],
) (*connect.Response[wmsv1.StockInOutResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	f := filterFromProto(req.Msg.Filter, orgID)

	rows, err := h.qry.StockInOut(ctx, f)
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.StockInOutRow, len(rows))
	for i := range rows {
		msgs[i] = stockInOutToProto(&rows[i])
	}
	return api.ResOK(&wmsv1.StockInOutResponse{Rows: msgs})
}

func (h *Handler) StockInOutExport(
	_ context.Context,
	_ *connect.Request[wmsv1.StockInOutExportRequest],
) (*connect.Response[wmsv1.StockInOutExportResponse], error) {
	return api.ResOK(&wmsv1.StockInOutExportResponse{})
}

// ── filter + scalar conversions ─────────────────────────────────────────────

const defaultLimit int32 = 20

// filterFromProto builds a domain.Filter from the shared ReportFilter,
// applying default pagination (page 1 / limit 20) when the caller omits it.
func filterFromProto(rf *wmsv1.ReportFilter, orgID string) domain.Filter {
	f := domain.Filter{OrgID: orgID, Limit: defaultLimit}
	if rf == nil {
		return f
	}
	f.ItemCode = optStr(rf.ItemCode)
	f.CustomerCode = optStr(rf.CustomerCode)

	input := rf.Input
	if input == nil {
		return f
	}
	f.Search = optStr(input.Search)
	if input.DateRange != nil {
		f.DateFrom = protoToTime(input.DateRange.From)
		f.DateTo = protoToTime(input.DateRange.To)
	}

	var page int32 = 1
	if input.Page > 0 {
		page = input.Page
	}
	if input.Limit > 0 {
		f.Limit = input.Limit
	}
	f.Offset = (page - 1) * f.Limit
	return f
}

func optStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// protoToTime converts a proto Timestamp pointer to a Go *time.Time.
func protoToTime(ts *timestamppb.Timestamp) *time.Time {
	if ts == nil {
		return nil
	}
	t := ts.AsTime()
	return &t
}

// timeToProto converts a nullable Go time to a proto Timestamp pointer.
func timeToProto(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

// ── row -> proto mappers ─────────────────────────────────────────────────────

func onHandToProto(row *domain.OnHandOutput) *wmsv1.OnHandRow {
	return &wmsv1.OnHandRow{
		Id:               row.ID,
		ItemCode:         row.ItemCode,
		ItemName:         row.ItemName,
		ItemPackageHu:    row.ItemPackageHU,
		BatchNo:          row.BatchNo,
		LotNo:            row.LotNo,
		CustomerId:       row.CustomerID,
		CustomerCode:     row.CustomerCode,
		Quantity:         row.Quantity,
		Volume:           row.Volume,
		Weight:           row.Weight,
		ItemExpiryDate:   timeToProto(row.ItemExpiryDate),
		ItemReceivedDate: timeToProto(row.ItemReceivedDate),
		RefId:            row.RefID,
		RefCode:          row.RefCode,
	}
}

func summaryToProto(row *domain.SummaryOutput) *wmsv1.SummaryRow {
	return &wmsv1.SummaryRow{
		ItemCode:      row.ItemCode,
		TotalQuantity: row.TotalQuantity,
		TotalVolume:   row.TotalVolume,
		TotalWeight:   row.TotalWeight,
	}
}

func transactionToProto(row *domain.TransactionOutput) *wmsv1.TransactionRow {
	return &wmsv1.TransactionRow{
		Id:            row.ID,
		ItemCode:      row.ItemCode,
		Type:          row.Type,
		Quantity:      row.Quantity,
		LocationCode:  row.LocationCode,
		RefCode:       row.RefCode,
		TransactionId: row.TransactionID,
		CreatedAt:     timestamppb.New(row.CreatedAt),
	}
}

func expiryDateToProto(row *domain.ExpiryDateOutput) *wmsv1.ExpiryDateRow {
	return &wmsv1.ExpiryDateRow{
		Id:               row.ID,
		ItemCode:         row.ItemCode,
		ItemName:         row.ItemName,
		BatchNo:          row.BatchNo,
		LotNo:            row.LotNo,
		Quantity:         row.Quantity,
		ItemExpiryDate:   timeToProto(row.ItemExpiryDate),
		ItemReceivedDate: timeToProto(row.ItemReceivedDate),
	}
}

func stockInOutToProto(row *domain.StockInOutOutput) *wmsv1.StockInOutRow {
	return &wmsv1.StockInOutRow{
		ItemCode: row.ItemCode,
		TotalIn:  row.TotalIn,
		TotalOut: row.TotalOut,
	}
}
