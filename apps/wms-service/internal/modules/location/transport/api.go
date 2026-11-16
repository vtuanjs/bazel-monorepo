package transport

import (
	"context"

	"connectrpc.com/connect"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/api"
	wmsv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1"
)

// Handler serves the global division catalog. No org is read from the
// context: these rows are not tenant-scoped.
type Handler struct {
	qry *usecase.Query
}

func NewHandler(qry *usecase.Query) *Handler {
	return &Handler{qry: qry}
}

func (h *Handler) ListProvinces(
	ctx context.Context,
	_ *connect.Request[wmsv1.ListProvincesRequest],
) (*connect.Response[wmsv1.ListProvincesResponse], error) {
	list, err := h.qry.ListProvinces(ctx)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*wmsv1.Province, len(list))
	for i := range list {
		msgs[i] = provinceToProto(&list[i])
	}
	return api.ResOK(&wmsv1.ListProvincesResponse{Provinces: msgs})
}

func (h *Handler) ListDistricts(
	ctx context.Context,
	req *connect.Request[wmsv1.ListDistrictsRequest],
) (*connect.Response[wmsv1.ListDistrictsResponse], error) {
	list, err := h.qry.ListDistricts(ctx, req.Msg.ProvinceId)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*wmsv1.District, len(list))
	for i := range list {
		msgs[i] = districtToProto(&list[i])
	}
	return api.ResOK(&wmsv1.ListDistrictsResponse{Districts: msgs})
}

func (h *Handler) ListWards(
	ctx context.Context,
	req *connect.Request[wmsv1.ListWardsRequest],
) (*connect.Response[wmsv1.ListWardsResponse], error) {
	list, err := h.qry.ListWards(ctx, req.Msg.DistrictId)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	msgs := make([]*wmsv1.Ward, len(list))
	for i := range list {
		msgs[i] = wardToProto(&list[i])
	}
	return api.ResOK(&wmsv1.ListWardsResponse{Wards: msgs})
}

func provinceToProto(p *domain.ProvinceOutput) *wmsv1.Province {
	if p == nil {
		return nil
	}
	return &wmsv1.Province{
		Id:                 p.ID,
		Name:               p.Name,
		NameWithType:       p.NameWithType,
		Type:               p.Type,
		Slug:               p.Slug,
		Lat:                p.Lat,
		Long:               p.Long,
		ThirdPartyLogistic: p.ThirdPartyLogistic,
	}
}

func districtToProto(d *domain.DistrictOutput) *wmsv1.District {
	if d == nil {
		return nil
	}
	return &wmsv1.District{
		Id:                 d.ID,
		ParentCode:         d.ParentCode,
		Name:               d.Name,
		NameWithType:       d.NameWithType,
		Type:               d.Type,
		Slug:               d.Slug,
		Path:               d.Path,
		PathWithType:       d.PathWithType,
		Latitude:           d.Latitude,
		Longitude:          d.Longitude,
		ThirdPartyLogistic: d.ThirdPartyLogistic,
	}
}

func wardToProto(w *domain.WardOutput) *wmsv1.Ward {
	if w == nil {
		return nil
	}
	return &wmsv1.Ward{
		Id:                 w.ID,
		ParentCode:         w.ParentCode,
		Name:               w.Name,
		NameWithType:       w.NameWithType,
		Type:               w.Type,
		Slug:               w.Slug,
		Path:               w.Path,
		PathWithType:       w.PathWithType,
		Latitude:           w.Latitude,
		Longitude:          w.Longitude,
		ThirdPartyLogistic: w.ThirdPartyLogistic,
	}
}
