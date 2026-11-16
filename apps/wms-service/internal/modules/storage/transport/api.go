package transport

import (
	"context"

	"connectrpc.com/connect"

	storageUsecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/storage/usecase"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// Handler implements wmsv1connect.StorageServiceHandler.
type Handler struct {
	createStorageLink *storageUsecase.Command
}

// NewHandler constructs a storage Handler.
func NewHandler(cmd *storageUsecase.Command) *Handler {
	return &Handler{createStorageLink: cmd}
}

// CreateStorageLink generates a presigned S3 upload URL.
func (h *Handler) CreateStorageLink(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateStorageLinkRequest],
) (*connect.Response[wmsv1.CreateStorageLinkResponse], error) {
	uploadURL, fileURL, err := h.createStorageLink.CreateStorageLink(ctx, req.Msg.FileName, req.Msg.ContentType)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&wmsv1.CreateStorageLinkResponse{
		UploadUrl: uploadURL,
		FileUrl:   fileURL,
	}), nil
}
