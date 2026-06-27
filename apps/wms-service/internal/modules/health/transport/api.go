package transport

import (
	"context"

	"connectrpc.com/connect"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

type Handler struct{}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) Check(
	ctx context.Context,
	_ *connect.Request[wmsv1.CheckRequest],
) (*connect.Response[wmsv1.CheckResponse], error) {
	return api.ResOK(&wmsv1.CheckResponse{Status: "ok"})
}
