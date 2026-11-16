package transport

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/usecase"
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

// The user id always comes from the auth context, never the request, so a
// caller cannot read or write someone else's settings.
func (h *Handler) GetUserSetting(
	ctx context.Context,
	_ *connect.Request[wmsv1.GetUserSettingRequest],
) (*connect.Response[wmsv1.GetUserSettingResponse], error) {
	out, err := h.qry.GetUserSetting(ctx, cserver.OrgIDFromCtx(ctx), cserver.UserIDFromCtx(ctx))
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	// out is nil when nothing has been saved yet; the field stays unset.
	return api.ResOK(&wmsv1.GetUserSettingResponse{UserSetting: toProto(out)})
}

func (h *Handler) SetUserSetting(
	ctx context.Context,
	req *connect.Request[wmsv1.SetUserSettingRequest],
) (*connect.Response[wmsv1.SetUserSettingResponse], error) {
	out, err := h.cmd.SetUserSetting(ctx, domain.SetUserSettingInput{
		OrgID:  cserver.OrgIDFromCtx(ctx),
		UserID: cserver.UserIDFromCtx(ctx),
		Key:    req.Msg.Key,
		Data:   req.Msg.Data,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.SetUserSettingResponse{UserSetting: toProto(out)})
}

func toProto(u *domain.UserSettingOutput) *wmsv1.UserSetting {
	if u == nil {
		return nil
	}
	return &wmsv1.UserSetting{
		Id:        u.ID,
		OrgId:     u.OrgID,
		UserId:    u.UserID,
		Setting:   u.Setting,
		CreatedAt: timestamppb.New(u.CreatedAt),
		UpdatedAt: timestamppb.New(u.UpdatedAt),
		Version:   u.Version,
	}
}
