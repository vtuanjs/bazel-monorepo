package transport

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	attachdomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// protoToTime converts a proto Timestamp pointer to a Go *time.Time.
func protoToTime(ts *timestamppb.Timestamp) *time.Time {
	if ts == nil {
		return nil
	}
	t := ts.AsTime()
	return &t
}

type Handler struct {
	cmd *usecase.Command
	qry *usecase.Query
}

func NewHandler(cmd *usecase.Command, qry *usecase.Query) *Handler {
	return &Handler{cmd: cmd, qry: qry}
}

func (h *Handler) RegisterDriver(
	ctx context.Context,
	req *connect.Request[wmsv1.RegisterDriverRequest],
) (*connect.Response[wmsv1.RegisterDriverResponse], error) {
	// PUBLIC — take orgID from request body (no auth context)
	out, err := h.cmd.RegisterDriver(ctx, domain.RegisterDriverInput{
		OrgID:        req.Msg.OrgId,
		VehiclePlate: req.Msg.VehiclePlate,
		DriverName:   req.Msg.DriverName,
		DriverPhone:  req.Msg.DriverPhone,
		DriverIDNo:   req.Msg.DriverIdNo,
		ScheduledAt:  protoToTime(req.Msg.ScheduledAt),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.RegisterDriverResponse{Checking: toProto(out)})
}

func (h *Handler) CreateChecking(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateCheckingRequest],
) (*connect.Response[wmsv1.CreateCheckingResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.CreateChecking(ctx, domain.CreateCheckingInput{
		OrgID:        orgID,
		VehiclePlate: req.Msg.VehiclePlate,
		DriverName:   req.Msg.DriverName,
		DriverPhone:  req.Msg.DriverPhone,
		DriverIDNo:   req.Msg.DriverIdNo,
		ScheduledAt:  protoToTime(req.Msg.ScheduledAt),
		Remark:       req.Msg.Remark,
		Attachments:  protoToAttachments(req.Msg.Attachments),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreateCheckingResponse{Checking: toProto(out)})
}

func (h *Handler) UpdateChecking(
	ctx context.Context,
	req *connect.Request[wmsv1.UpdateCheckingRequest],
) (*connect.Response[wmsv1.UpdateCheckingResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.UpdateChecking(ctx, domain.UpdateCheckingInput{
		ID:           req.Msg.Id,
		OrgID:        orgID,
		Status:       protoStatusToDomain(req.Msg.Status),
		VehiclePlate: req.Msg.VehiclePlate,
		DriverName:   req.Msg.DriverName,
		DriverPhone:  req.Msg.DriverPhone,
		DriverIDNo:   req.Msg.DriverIdNo,
		ScheduledAt:  protoToTime(req.Msg.ScheduledAt),
		CheckedAt:    protoToTime(req.Msg.CheckedAt),
		Remark:       req.Msg.Remark,
		Attachments:  protoToAttachments(req.Msg.Attachments),
		Version:      req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UpdateCheckingResponse{Checking: toProto(out)})
}

func (h *Handler) DeleteChecking(
	ctx context.Context,
	req *connect.Request[wmsv1.DeleteCheckingRequest],
) (*connect.Response[wmsv1.DeleteCheckingResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	if err := h.cmd.DeleteChecking(ctx, domain.DeleteCheckingInput{
		ID:      req.Msg.Id,
		OrgID:   orgID,
		Version: req.Msg.Version,
	}); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.DeleteCheckingResponse{Success: true})
}

func (h *Handler) GetChecking(
	ctx context.Context,
	req *connect.Request[wmsv1.GetCheckingRequest],
) (*connect.Response[wmsv1.GetCheckingResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.GetChecking(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetCheckingResponse{Checking: toProto(out)})
}

func (h *Handler) ListCheckings(
	ctx context.Context,
	req *connect.Request[wmsv1.ListCheckingsRequest],
) (*connect.Response[wmsv1.ListCheckingsResponse], error) {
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

	list, total, err := h.qry.ListCheckings(ctx, domain.ListCheckingsInput{
		OrgID:  orgID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.Checking, len(list))
	for i := range list {
		msgs[i] = toProto(&list[i])
	}
	return api.ResOK(&wmsv1.ListCheckingsResponse{
		Checkings: msgs,
		Total:     total,
	})
}

func (h *Handler) ExportCheckings(
	ctx context.Context,
	_ *connect.Request[wmsv1.ExportCheckingsRequest],
) (*connect.Response[wmsv1.ExportCheckingsResponse], error) {
	return api.ResOK(&wmsv1.ExportCheckingsResponse{})
}

// --- helpers ---

func toProto(c *domain.CheckingOutput) *wmsv1.Checking {
	if c == nil {
		return nil
	}
	msg := &wmsv1.Checking{
		Id:           c.ID,
		OrgId:        c.OrgID,
		Code:         c.Code,
		Status:       domainStatusToProto(c.Status),
		VehiclePlate: c.VehiclePlate,
		DriverName:   c.DriverName,
		DriverPhone:  c.DriverPhone,
		DriverIdNo:   c.DriverIDNo,
		Remark:       c.Remark,
		CreatedAt:    timestamppb.New(c.CreatedAt),
		UpdatedAt:    timestamppb.New(c.UpdatedAt),
	}
	if c.ScheduledAt != nil {
		msg.ScheduledAt = timestamppb.New(*c.ScheduledAt)
	}
	if c.CheckedAt != nil {
		msg.CheckedAt = timestamppb.New(*c.CheckedAt)
	}
	if len(c.Attachments) > 0 {
		msg.Attachments = attachmentsToProto(c.Attachments)
	}
	return msg
}

func domainStatusToProto(s domain.CheckingStatus) wmsv1.CheckingStatus {
	switch s {
	case domain.StatusDraft:
		return wmsv1.CheckingStatus_CHECKING_STATUS_DRAFT
	case domain.StatusChecking:
		return wmsv1.CheckingStatus_CHECKING_STATUS_CHECKING
	case domain.StatusApproved:
		return wmsv1.CheckingStatus_CHECKING_STATUS_APPROVED
	case domain.StatusRejected:
		return wmsv1.CheckingStatus_CHECKING_STATUS_REJECTED
	default:
		return wmsv1.CheckingStatus_CHECKING_STATUS_UNSPECIFIED
	}
}

func protoStatusToDomain(s wmsv1.CheckingStatus) domain.CheckingStatus {
	switch s {
	case wmsv1.CheckingStatus_CHECKING_STATUS_DRAFT:
		return domain.StatusDraft
	case wmsv1.CheckingStatus_CHECKING_STATUS_CHECKING:
		return domain.StatusChecking
	case wmsv1.CheckingStatus_CHECKING_STATUS_APPROVED:
		return domain.StatusApproved
	case wmsv1.CheckingStatus_CHECKING_STATUS_REJECTED:
		return domain.StatusRejected
	default:
		return domain.StatusDraft
	}
}

func protoToAttachments(msgs []*wmsv1.Attachment) []attachdomain.AttachmentInput {
	if len(msgs) == 0 {
		return nil
	}
	out := make([]attachdomain.AttachmentInput, len(msgs))
	for i, a := range msgs {
		ft := a.Type
		var ftPtr *string
		if ft != "" {
			ftPtr = &ft
		}
		var sizePtr *int64
		if a.Size > 0 {
			s := a.Size
			sizePtr = &s
		}
		out[i] = attachdomain.AttachmentInput{
			URL:      a.Url,
			Name:     a.Name,
			FileType: ftPtr,
			Size:     sizePtr,
		}
	}
	return out
}

func attachmentsToProto(attachments []attachdomain.Attachment) []*wmsv1.Attachment {
	out := make([]*wmsv1.Attachment, len(attachments))
	for i, a := range attachments {
		ft := ""
		if a.FileType != nil {
			ft = *a.FileType
		}
		var size int64
		if a.Size != nil {
			size = *a.Size
		}
		out[i] = &wmsv1.Attachment{
			Url:  a.URL,
			Name: a.Name,
			Type: ft,
			Size: size,
		}
	}
	return out
}
