package transport

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/usecase"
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

func (h *Handler) CreateDriver(
	ctx context.Context,
	req *connect.Request[wmsv1.CreateDriverRequest],
) (*connect.Response[wmsv1.CreateDriverResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.CreateDriver(ctx, domain.CreateDriverInput{
		OrgID:  orgID,
		UserID: optionalStr(req.Msg.UserId),

		Name:              req.Msg.Name,
		Phone:             req.Msg.Phone,
		Email:             req.Msg.Email,
		IDCardNo:          req.Msg.IdCardNo,
		IDCardIssuedDate:  protoTime(req.Msg.IdCardIssuedDate),
		IDCardIssuedPlace: req.Msg.IdCardIssuedPlace,
		Address:           addressFromProto(req.Msg.Address),

		LicenseNo:         req.Msg.LicenseNo,
		LicenseExpiryDate: protoTime(req.Msg.LicenseExpiryDate),
		LicenseType:       licenseTypeFromProto(req.Msg.LicenseType),

		EmergencyContactPhone: optionalStr(req.Msg.EmergencyContactPhone),

		BankName:          bankNameFromProto(req.Msg.BankName),
		BankAccountNumber: optionalStr(req.Msg.BankAccountNumber),
		BankAccountName:   optionalStr(req.Msg.BankAccountName),
		BankBranchName:    optionalStr(req.Msg.BankBranchName),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.CreateDriverResponse{Driver: toProto(out)})
}

func (h *Handler) UpdateDriver(
	ctx context.Context,
	req *connect.Request[wmsv1.UpdateDriverRequest],
) (*connect.Response[wmsv1.UpdateDriverResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.UpdateDriver(ctx, domain.UpdateDriverInput{
		ID:    req.Msg.Id,
		OrgID: orgID,

		Name:              req.Msg.Name,
		Email:             req.Msg.Email,
		IDCardNo:          req.Msg.IdCardNo,
		IDCardIssuedDate:  protoTime(req.Msg.IdCardIssuedDate),
		IDCardIssuedPlace: req.Msg.IdCardIssuedPlace,
		Address:           addressFromProto(req.Msg.Address),

		LicenseNo:         req.Msg.LicenseNo,
		LicenseExpiryDate: protoTime(req.Msg.LicenseExpiryDate),
		LicenseType:       licenseTypeFromProto(req.Msg.LicenseType),

		EmergencyContactPhone: optionalStr(req.Msg.EmergencyContactPhone),

		BankName:          bankNameFromProto(req.Msg.BankName),
		BankAccountNumber: optionalStr(req.Msg.BankAccountNumber),
		BankAccountName:   optionalStr(req.Msg.BankAccountName),
		BankBranchName:    optionalStr(req.Msg.BankBranchName),

		Status:  statusFromProto(req.Msg.Status),
		Version: req.Msg.Version,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.UpdateDriverResponse{Driver: toProto(out)})
}

func (h *Handler) DeleteDriver(
	ctx context.Context,
	req *connect.Request[wmsv1.DeleteDriverRequest],
) (*connect.Response[wmsv1.DeleteDriverResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	if err := h.cmd.DeleteDriver(ctx, domain.DeleteDriverInput{
		ID:      req.Msg.Id,
		OrgID:   orgID,
		Version: req.Msg.Version,
	}); err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.DeleteDriverResponse{Success: true})
}

func (h *Handler) GetDriver(
	ctx context.Context,
	req *connect.Request[wmsv1.GetDriverRequest],
) (*connect.Response[wmsv1.GetDriverResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.GetDriver(ctx, req.Msg.Id, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.GetDriverResponse{Driver: toProto(out)})
}

func (h *Handler) ListDrivers(
	ctx context.Context,
	req *connect.Request[wmsv1.ListDriversRequest],
) (*connect.Response[wmsv1.ListDriversResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	search, page, limit := listInput(req.Msg.Input)

	list, total, err := h.qry.ListDrivers(ctx, domain.ListDriversInput{
		OrgID:  orgID,
		Search: search,
		Filter: filterFromProto(req.Msg.Filter),
		Limit:  limit,
		Offset: (page - 1) * limit,
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.Driver, len(list))
	for i := range list {
		msgs[i] = toProto(&list[i])
	}
	return api.ResOK(&wmsv1.ListDriversResponse{Drivers: msgs, Total: total})
}

func (h *Handler) ExportDrivers(
	ctx context.Context,
	req *connect.Request[wmsv1.ExportDriversRequest],
) (*connect.Response[wmsv1.ExportDriversResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)

	var search string
	if req.Msg.Input != nil {
		search = req.Msg.Input.Search
	}

	rows, err := h.qry.ExportDrivers(ctx, domain.ExportDriversInput{
		OrgID:  orgID,
		Search: search,
		Filter: filterFromProto(req.Msg.Filter),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}

	msgs := make([]*wmsv1.ExportDriverRow, len(rows))
	for i, cells := range rows {
		msgs[i] = &wmsv1.ExportDriverRow{Cells: cells}
	}
	return api.ResOK(&wmsv1.ExportDriversResponse{Rows: msgs})
}

// MobileGetDriver serves the driver's own record. The caller is identified by
// its token inside the usecase, so no id travels on the request.
func (h *Handler) MobileGetDriver(
	ctx context.Context,
	_ *connect.Request[wmsv1.MobileGetDriverRequest],
) (*connect.Response[wmsv1.MobileGetDriverResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.qry.MobileGetDriver(ctx, orgID)
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.MobileGetDriverResponse{Driver: toProto(out)})
}

func (h *Handler) MobileUpdateDriver(
	ctx context.Context,
	req *connect.Request[wmsv1.MobileUpdateDriverRequest],
) (*connect.Response[wmsv1.MobileUpdateDriverResponse], error) {
	orgID := cserver.OrgIDFromCtx(ctx)
	out, err := h.cmd.MobileUpdateDriver(ctx, domain.MobileUpdateDriverInput{
		OrgID:  orgID,
		Email:  req.Msg.Email,
		Avatar: attachmentFromProto(req.Msg.Avatar),
	})
	if err != nil {
		return nil, api.NewRPCError(err)
	}
	return api.ResOK(&wmsv1.MobileUpdateDriverResponse{Driver: toProto(out)})
}

// ── proto <-> domain ─────────────────────────────────────────────────────────

// listInput unpacks the shared ListInput, defaulting to page 1 / 20 per page.
func listInput(in *wmsv1.ListInput) (search string, page, limit int32) {
	page, limit = 1, 20
	if in == nil {
		return search, page, limit
	}
	search = in.Search
	if in.Page > 0 {
		page = in.Page
	}
	if in.Limit > 0 {
		limit = in.Limit
	}
	return search, page, limit
}

func filterFromProto(f *wmsv1.DriverFilter) domain.DriverFilter {
	out := domain.DriverFilter{}
	if f == nil {
		return out
	}
	out.LicenseType = licenseTypeFromProto(f.LicenseType)
	out.Status = statusFromProto(f.Status)
	out.BankName = bankNameFromProto(f.BankName)
	out.IgnoreIDs = f.IgnoreIds
	for _, t := range f.LicenseTypes {
		out.LicenseTypes = append(out.LicenseTypes, domain.LicenseType(t))
	}
	for _, s := range f.Statuses {
		out.Statuses = append(out.Statuses, domain.Status(s))
	}
	out.LicenseExpiryFrom, out.LicenseExpiryTo = dateRange(f.LicenseExpiryDate)
	out.CreatedFrom, out.CreatedTo = dateRange(f.CreatedAt)
	return out
}

func dateRange(r *wmsv1.DateRange) (from, to *time.Time) {
	if r == nil {
		return nil, nil
	}
	if r.From != nil {
		v := r.From.AsTime()
		from = &v
	}
	if r.To != nil {
		v := r.To.AsTime()
		to = &v
	}
	return from, to
}

func protoTime(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime()
}

func licenseTypeFromProto(s string) *domain.LicenseType {
	if s == "" {
		return nil
	}
	v := domain.LicenseType(s)
	return &v
}

func bankNameFromProto(s string) *domain.BankName {
	if s == "" {
		return nil
	}
	v := domain.BankName(s)
	return &v
}

func statusFromProto(s string) *domain.Status {
	if s == "" {
		return nil
	}
	v := domain.Status(s)
	return &v
}

func optionalStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func addressFromProto(a *wmsv1.DriverAddress) *domain.Address {
	if a == nil {
		return nil
	}
	return &domain.Address{
		Name:       a.Name,
		Path:       a.Path,
		Street:     a.Street,
		Province:   a.Province,
		ProvinceID: a.ProvinceId,
		District:   a.District,
		DistrictID: a.DistrictId,
		Ward:       a.Ward,
		WardID:     a.WardId,
		Landmark:   a.Landmark,
		Country:    a.Country,
		Latitude:   a.Latitude,
		Longitude:  a.Longitude,
		Link:       a.Link,
	}
}

func addressToProto(a *domain.Address) *wmsv1.DriverAddress {
	if a == nil {
		return nil
	}
	return &wmsv1.DriverAddress{
		Name:       a.Name,
		Path:       a.Path,
		Street:     a.Street,
		Province:   a.Province,
		ProvinceId: a.ProvinceID,
		District:   a.District,
		DistrictId: a.DistrictID,
		Ward:       a.Ward,
		WardId:     a.WardID,
		Landmark:   a.Landmark,
		Country:    a.Country,
		Latitude:   a.Latitude,
		Longitude:  a.Longitude,
		Link:       a.Link,
	}
}

func attachmentFromProto(a *wmsv1.Attachment) *domain.Attachment {
	if a == nil {
		return nil
	}
	return &domain.Attachment{URL: a.Url, Name: a.Name, Type: a.Type, Size: a.Size}
}

func attachmentToProto(a *domain.Attachment) *wmsv1.Attachment {
	if a == nil {
		return nil
	}
	return &wmsv1.Attachment{Url: a.URL, Name: a.Name, Type: a.Type, Size: a.Size}
}

func toProto(d *domain.DriverOutput) *wmsv1.Driver {
	if d == nil {
		return nil
	}
	return &wmsv1.Driver{
		Id:     d.ID,
		OrgId:  d.OrgID,
		Code:   d.Code,
		UserId: d.UserID,

		Name:              d.Name,
		Phone:             d.Phone,
		Email:             d.Email,
		IdCardNo:          d.IDCardNo,
		IdCardIssuedDate:  timestamppb.New(d.IDCardIssuedDate),
		IdCardIssuedPlace: d.IDCardIssuedPlace,
		Address:           addressToProto(d.Address),
		Avatar:            attachmentToProto(d.Avatar),

		LicenseNo:         d.LicenseNo,
		LicenseExpiryDate: timestamppb.New(d.LicenseExpiryDate),
		LicenseType:       d.LicenseType,

		EmergencyContactPhone: d.EmergencyContactPhone,

		BankName:          d.BankName,
		BankAccountNumber: d.BankAccountNumber,
		BankAccountName:   d.BankAccountName,
		BankBranchName:    d.BankBranchName,

		Status:    d.Status,
		CreatedAt: timestamppb.New(d.CreatedAt),
		UpdatedAt: timestamppb.New(d.UpdatedAt),
		Version:   d.Version,
	}
}
