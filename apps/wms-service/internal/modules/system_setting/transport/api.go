package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/usecase"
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

func (h *Handler) GetSystemSetting(
	ctx context.Context,
	req *connect.Request[wmsv1.GetSystemSettingRequest],
) (*connect.Response[wmsv1.GetSystemSettingResponse], error) {
	out, err := h.qry.GetSystemSetting(ctx, cserver.OrgIDFromCtx(ctx), domain.Type(req.Msg.SettingType))
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	// out is nil when no token is stored for that carrier; the field stays unset.
	return api.ResOK(&wmsv1.GetSystemSettingResponse{SystemSetting: toProto(out)})
}

func (h *Handler) SaveSystemSetting(
	ctx context.Context,
	req *connect.Request[wmsv1.SaveSystemSettingRequest],
) (*connect.Response[wmsv1.SaveSystemSettingResponse], error) {
	out, err := h.cmd.SaveSystemSetting(ctx, domain.SaveSystemSettingInput{
		OrgID:       cserver.OrgIDFromCtx(ctx),
		SettingType: domain.Type(req.Msg.SettingType),
		AccessToken: req.Msg.AccessToken,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.SaveSystemSettingResponse{SystemSetting: toProto(out)})
}

func toProto(s *domain.SystemSettingOutput) *wmsv1.SystemSetting {
	if s == nil {
		return nil
	}
	return &wmsv1.SystemSetting{
		Id:          s.ID,
		OrgId:       s.OrgID,
		SettingType: s.SettingType,
		AccessToken: s.AccessToken,
		CreatedAt:   timestamppb.New(s.CreatedAt),
		UpdatedAt:   timestamppb.New(s.UpdatedAt),
		Version:     s.Version,
	}
}
