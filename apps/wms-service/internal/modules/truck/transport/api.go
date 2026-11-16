package transport

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/usecase"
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

func (h *Handler) CreateTruck(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateTruckRequest],
) (*connect.Response[wmsv1.CreateTruckResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.CreateTruck(ctx, domain.CreateTruckInput{
		OrgID:         orgID,
		General:       toGeneral(req.Msg.General),
		Specification: toSpecification(req.Msg.Specification),
		Additional:    toAdditional(req.Msg.Additional),
		Status:        domain.Status(req.Msg.Status),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreateTruckResponse{Truck: toProto(out)})
}

func (h *Handler) UpdateTruck(
	ctx context.Context,
	req *connect.Request[wmsv1.UpdateTruckRequest],
) (*connect.Response[wmsv1.UpdateTruckResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.UpdateTruck(ctx, domain.UpdateTruckInput{
		ID:            req.Msg.Id,
		OrgID:         orgID,
		General:       toGeneral(req.Msg.General),
		Specification: toSpecification(req.Msg.Specification),
		Additional:    toAdditional(req.Msg.Additional),
		Status:        domain.Status(req.Msg.Status),
		Version:       req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UpdateTruckResponse{Truck: toProto(out)})
}

func (h *Handler) DeleteTruck(
	ctx context.Context,
	req *connect.Request[wmsv1.DeleteTruckRequest],
) (*connect.Response[wmsv1.DeleteTruckResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	if err := h.cmd.DeleteTruck(ctx, domain.DeleteTruckInput{
		ID:      req.Msg.Id,
		OrgID:   orgID,
		Version: req.Msg.Version,
	}); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.DeleteTruckResponse{Success: true})
}

func (h *Handler) GetTruck(
	ctx context.Context,
	req *connect.Request[wmsv1.GetTruckRequest],
) (*connect.Response[wmsv1.GetTruckResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.GetTruck(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetTruckResponse{Truck: toProto(out)})
}

func (h *Handler) ListTrucks(
	ctx context.Context,
	req *connect.Request[wmsv1.ListTrucksRequest],
) (*connect.Response[wmsv1.ListTrucksResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)

	var search string
	var page, limit int32 = 1, 20
	if input := req.Msg.Input; input != nil {
		search = input.Search
		if input.Page > 0 {
			page = input.Page
		}
		if input.Limit > 0 {
			limit = input.Limit
		}
	}

	list, total, err := h.qry.ListTrucks(ctx, domain.ListTrucksInput{
		OrgID:  orgID,
		Search: search,
		Filter: toFilter(req.Msg.Filter),
		Limit:  limit,
		Offset: (page - 1) * limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.ListTrucksResponse{Trucks: toProtoList(list), Total: total})
}

func (h *Handler) AllTrucks(
	ctx context.Context,
	req *connect.Request[wmsv1.AllTrucksRequest],
) (*connect.Response[wmsv1.AllTrucksResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	list, err := h.qry.AllTrucks(ctx, domain.AllTrucksInput{
		OrgID:  orgID,
		Search: req.Msg.Search,
		Filter: toFilter(req.Msg.Filter),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.AllTrucksResponse{Trucks: toProtoList(list)})
}

func (h *Handler) GetTrucksByCodes(
	ctx context.Context,
	req *connect.Request[wmsv1.GetTrucksByCodesRequest],
) (*connect.Response[wmsv1.GetTrucksByCodesResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	list, err := h.qry.GetTrucksByCodes(ctx, orgID, req.Msg.Codes)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetTrucksByCodesResponse{Trucks: toProtoList(list)})
}

// ExportTrucks is a placeholder, matching the other export RPCs in this service
// (the file-generation pipeline is not migrated yet).
func (h *Handler) ExportTrucks(
	_ context.Context,
	_ *connect.Request[wmsv1.ExportTrucksRequest],
) (*connect.Response[wmsv1.ExportTrucksResponse], error) {
	return api.ResOK(&wmsv1.ExportTrucksResponse{})
}

// ── request → domain ──────────────────────────────────────────────

func toGeneral(g *wmsv1.TruckGeneral) domain.General {
	if g == nil {
		return domain.General{}
	}
	out := domain.General{
		TruckPlate:              g.TruckPlate,
		TruckType:               domain.Type(g.TruckType),
		Brand:                   optionalStr(g.Brand),
		TruckModel:              optionalStr(g.TruckModel),
		ManufactureDate:         optionalTime(g.ManufactureDate),
		Color:                   optionalStr(g.Color),
		EngineNumber:            optionalStr(g.EngineNumber),
		ChassisNumber:           optionalStr(g.ChassisNumber),
		RegistrationCapacity:    optionalFloat(g.RegistrationCapacity),
		RegistrationNumber:      optionalStr(g.RegistrationNumber),
		RegistrationExpiryDate:  optionalTime(g.RegistrationExpiryDate),
		SubsidizedEffectiveDate: optionalTime(g.SubsidizedEffectiveDate),
	}
	if g.TrailerType != "" {
		v := domain.TrailerType(g.TrailerType)
		out.TrailerType = &v
	}
	if g.GpsProvider != "" {
		v := domain.GPSProvider(g.GpsProvider)
		out.GPSProvider = &v
	}
	return out
}

func toSpecification(s *wmsv1.TruckSpecification) domain.Specification {
	if s == nil {
		return domain.Specification{}
	}
	return domain.Specification{
		CapacityByTon: optionalFloat(s.CapacityByTon),
		CapacityByCBM: optionalFloat(s.CapacityByCbm),
		CargoLength:   optionalFloat(s.CargoLength),
		SupportFuel:   optionalFloat(s.SupportFuel),
	}
}

func toAdditional(a *wmsv1.TruckAdditional) domain.Additional {
	if a == nil {
		return domain.Additional{}
	}
	return domain.Additional{
		OperationParty:          optionalStr(a.OperationParty),
		PhysicalInsuranceNo:     optionalStr(a.PhysicalInsuranceNo),
		PhysicalInsuranceExpiry: optionalTime(a.PhysicalInsuranceExpiry),
		BankExpiry:              optionalTime(a.BankExpiry),
	}
}

func toFilter(f *wmsv1.TruckFilter) domain.TruckFilter {
	if f == nil {
		return domain.TruckFilter{}
	}
	out := domain.TruckFilter{
		TruckTypes: f.TruckTypes,
		IgnoreIDs:  f.IgnoreIds,
	}
	if f.TruckType != "" {
		v := domain.Type(f.TruckType)
		out.TruckType = &v
	}
	if f.TrailerType != "" {
		v := domain.TrailerType(f.TrailerType)
		out.TrailerType = &v
	}
	if f.Status != "" {
		v := domain.Status(f.Status)
		out.Status = &v
	}
	if r := f.Capacity; r != nil {
		out.CapacityMin, out.CapacityMax = optionalFloat(r.Min), optionalFloat(r.Max)
	}
	if r := f.Cbm; r != nil {
		out.CBMMin, out.CBMMax = optionalFloat(r.Min), optionalFloat(r.Max)
	}
	if r := f.RegistrationExpiryDate; r != nil {
		out.RegistrationExpiryFrom, out.RegistrationExpiryTo = optionalTime(r.From), optionalTime(r.To)
	}
	if r := f.InsuranceExpiryDate; r != nil {
		out.InsuranceExpiryFrom, out.InsuranceExpiryTo = optionalTime(r.From), optionalTime(r.To)
	}
	if r := f.BankExpiryDate; r != nil {
		out.BankExpiryFrom, out.BankExpiryTo = optionalTime(r.From), optionalTime(r.To)
	}
	if r := f.CreatedAt; r != nil {
		out.CreatedFrom, out.CreatedTo = optionalTime(r.From), optionalTime(r.To)
	}
	return out
}

func optionalStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// optionalFloat treats 0 as "unset". Every numeric truck field is a capacity or
// a length, where 0 carries no meaning of its own.
func optionalFloat(v float64) *float64 {
	if v == 0 {
		return nil
	}
	return &v
}

func optionalTime(ts *timestamppb.Timestamp) *time.Time {
	if ts == nil {
		return nil
	}
	t := ts.AsTime()
	return &t
}

// ── domain → response ─────────────────────────────────────────────

func toProtoList(list []domain.TruckOutput) []*wmsv1.Truck {
	msgs := make([]*wmsv1.Truck, len(list))
	for i := range list {
		msgs[i] = toProto(&list[i])
	}
	return msgs
}

func toProto(t *domain.TruckOutput) *wmsv1.Truck {
	if t == nil {
		return nil
	}
	return &wmsv1.Truck{
		Id:    t.ID,
		OrgId: t.OrgID,
		Code:  t.Code,
		General: &wmsv1.TruckGeneral{
			TruckPlate:              t.General.TruckPlate,
			TruckType:               t.General.TruckType,
			TrailerType:             t.General.TrailerType,
			Brand:                   t.General.Brand,
			TruckModel:              t.General.TruckModel,
			ManufactureDate:         api.NulableTimeToProto(t.General.ManufactureDate),
			Color:                   t.General.Color,
			EngineNumber:            t.General.EngineNumber,
			ChassisNumber:           t.General.ChassisNumber,
			GpsProvider:             t.General.GPSProvider,
			RegistrationCapacity:    t.General.RegistrationCapacity,
			RegistrationNumber:      t.General.RegistrationNumber,
			RegistrationExpiryDate:  api.NulableTimeToProto(t.General.RegistrationExpiryDate),
			SubsidizedEffectiveDate: api.NulableTimeToProto(t.General.SubsidizedEffectiveDate),
			Driver:                  t.General.Driver,
		},
		Specification: &wmsv1.TruckSpecification{
			CapacityByTon: t.Specification.CapacityByTon,
			CapacityByCbm: t.Specification.CapacityByCBM,
			CargoLength:   t.Specification.CargoLength,
			SupportFuel:   t.Specification.SupportFuel,
		},
		Additional: &wmsv1.TruckAdditional{
			OperationParty:          t.Additional.OperationParty,
			PhysicalInsuranceNo:     t.Additional.PhysicalInsuranceNo,
			PhysicalInsuranceExpiry: api.NulableTimeToProto(t.Additional.PhysicalInsuranceExpiry),
			BankExpiry:              api.NulableTimeToProto(t.Additional.BankExpiry),
		},
		Status:           t.Status,
		Vehicle:          t.Vehicle,
		LegacyAdditional: t.LegacyAdditional,
		Attachment:       t.Attachment,
		CreatedAt:        timestamppb.New(t.CreatedAt),
		UpdatedAt:        timestamppb.New(t.UpdatedAt),
		Version:          t.Version,
	}
}
