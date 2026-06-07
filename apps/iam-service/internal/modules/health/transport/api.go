package transport

import (
	"context"

	"connectrpc.com/connect"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1"
)

type Handler struct{}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) Check(
	ctx context.Context,
	_ *connect.Request[iamv1.CheckRequest],
) (*connect.Response[iamv1.CheckResponse], error) {
	return api.ResOK(&iamv1.CheckResponse{Status: "ok"})
}
