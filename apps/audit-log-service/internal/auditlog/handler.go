package auditlog

import (
	"context"

	"connectrpc.com/connect"
	auditv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/audit/v1"
)

// Handler implements the AuditLogService ConnectRPC contract — the synchronous
// ingestion path. It maps proto records to domain types and delegates to the
// shared Service.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// CreateAuditLogs persists the submitted records in a single batch and returns
// how many were accepted.
func (h *Handler) CreateAuditLogs(
	ctx context.Context,
	req *connect.Request[auditv1.CreateAuditLogsRequest],
) (*connect.Response[auditv1.CreateAuditLogsResponse], error) {
	in := req.Msg.GetLogs()
	logs := make([]AuditLog, 0, len(in))
	for _, p := range in {
		logs = append(logs, fromProto(p))
	}

	if err := h.svc.Insert(ctx, logs); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return connect.NewResponse(&auditv1.CreateAuditLogsResponse{
		Inserted: int32(len(logs)),
	}), nil
}
