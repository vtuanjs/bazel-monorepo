package main

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"connectrpc.com/connect"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/constants"
	cserver "github.com/vtuanjsorg/monorepo/libs/go/cserver"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
	"github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1/iamv1connect"
	"github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1/wmsv1connect"
)

// proceduleRules declares every gRPC procedure and its required access level.
//
//	nil        = unauthenticated (public)
//	[]Role{}   = valid token required (any authenticated caller)
//	[]Role{…}  = valid token + one of the listed roles required
var proceduleRules = map[string][]constants.Role{
	// StorageService — any authenticated user
	wmsv1connect.StorageServiceCreateStorageLinkProcedure: {},
	// WarehouseService — any authenticated user
	wmsv1connect.WarehouseServiceAllWarehousesProcedure:            {},
	wmsv1connect.WarehouseServiceListWarehouseZonesProcedure:       {},
	wmsv1connect.WarehouseServiceGetWarehouseZoneProcedure:         {},
	wmsv1connect.WarehouseServiceCreateWarehouseZoneProcedure:      {},
	wmsv1connect.WarehouseServiceUpdateWarehouseZoneProcedure:      {},
	wmsv1connect.WarehouseServiceDeleteWarehouseZoneProcedure:      {},
	wmsv1connect.WarehouseServiceExportWarehouseZonesProcedure:     {},
	wmsv1connect.WarehouseServiceListWarehouseLocationsProcedure:   {},
	wmsv1connect.WarehouseServiceGetWarehouseLocationProcedure:     {},
	wmsv1connect.WarehouseServiceCreateWarehouseLocationProcedure:  {},
	wmsv1connect.WarehouseServiceUpdateWarehouseLocationProcedure:  {},
	wmsv1connect.WarehouseServiceDeleteWarehouseLocationProcedure:  {},
	wmsv1connect.WarehouseServiceExportWarehouseLocationsProcedure: {},
	wmsv1connect.ProductServiceListProductGroupsProcedure:          {},
	wmsv1connect.ProductServiceGetProductGroupProcedure:            {},
	wmsv1connect.ProductServiceCreateProductGroupProcedure:         {},
	wmsv1connect.ProductServiceUpdateProductGroupProcedure:         {},
	wmsv1connect.ProductServiceDeleteProductGroupProcedure:         {},
	wmsv1connect.ProductServiceExportProductGroupsProcedure:        {},
	// LabelService — any authenticated user
	wmsv1connect.LabelServiceListLabelsProcedure:   {},
	wmsv1connect.LabelServiceGetLabelProcedure:     {},
	wmsv1connect.LabelServiceCreateLabelProcedure:  {},
	wmsv1connect.LabelServiceUpdateLabelProcedure:  {},
	wmsv1connect.LabelServiceDeleteLabelProcedure:  {},
	wmsv1connect.LabelServiceExportLabelsProcedure: {},
	// UserSettingService — any authenticated user; scoped to the caller
	wmsv1connect.UserSettingServiceGetUserSettingProcedure: {},
	wmsv1connect.UserSettingServiceSetUserSettingProcedure: {},
	// LocationService — PUBLIC. Global VN administrative divisions, no org
	// scoping and nothing sensitive; legacy TMS already served these
	// unauthenticated at /public/locations/* (OMS gated them behind ClientAuth,
	// the looser surface wins since the data is identical).
	wmsv1connect.LocationServiceListProvincesProcedure: nil,
	wmsv1connect.LocationServiceListDistrictsProcedure: nil,
	wmsv1connect.LocationServiceListWardsProcedure:     nil,
	// MetadataService — any authenticated user (legacy: @Permissions([]) in WMS
	// and TMS; OMS gated these on SETTINGS_* codes, reconcile when the OMS
	// permission enum is ported)
	wmsv1connect.MetadataServiceListMetadataProcedure:   {},
	wmsv1connect.MetadataServiceAllMetadataProcedure:    {},
	wmsv1connect.MetadataServiceGetMetadataProcedure:    {},
	wmsv1connect.MetadataServiceCreateMetadataProcedure: {},
	wmsv1connect.MetadataServiceUpdateMetadataProcedure: {},
	wmsv1connect.MetadataServiceDeleteMetadataProcedure: {},
	wmsv1connect.MetadataServiceResyncMetadataProcedure: {},
	// CustomFieldService / CustomFieldMappingService — any authenticated user.
	// Every legacy WMS and TMS controller method carried @Permissions([]), i.e.
	// authentication only, with no permission code (the TMS custom.field
	// controller does not even import Permissions on some routes). The mobile
	// list came from the TMS @MobileAuth controller, which is the same JWT.
	wmsv1connect.CustomFieldServiceListCustomFieldsProcedure:                    {},
	wmsv1connect.CustomFieldServiceAllCustomFieldsProcedure:                     {},
	wmsv1connect.CustomFieldServiceAllUnmappedCustomFieldsProcedure:             {},
	wmsv1connect.CustomFieldServiceGetCustomFieldProcedure:                      {},
	wmsv1connect.CustomFieldServiceUniqueCustomFieldProcedure:                   {},
	wmsv1connect.CustomFieldServiceCreateCustomFieldProcedure:                   {},
	wmsv1connect.CustomFieldServiceUpdateCustomFieldProcedure:                   {},
	wmsv1connect.CustomFieldServiceDeleteCustomFieldProcedure:                   {},
	wmsv1connect.CustomFieldMappingServiceAllCustomFieldMappingsProcedure:       {},
	wmsv1connect.CustomFieldMappingServiceMobileAllCustomFieldMappingsProcedure: {},
	wmsv1connect.CustomFieldMappingServiceGetCustomFieldMappingProcedure:        {},
	wmsv1connect.CustomFieldMappingServiceCreateCustomFieldMappingProcedure:     {},
	wmsv1connect.CustomFieldMappingServiceUpdateCustomFieldMappingProcedure:     {},
	wmsv1connect.CustomFieldMappingServiceResortCustomFieldMappingProcedure:     {},
	wmsv1connect.CustomFieldMappingServiceDeleteCustomFieldMappingProcedure:     {},
	// SystemSettingService — the rows hold live 3PL carrier credentials, so
	// these are admin-only rather than the usual `{}`. Legacy OMS exposed no
	// controller at all (the module was reachable only in-process from the cron
	// job and the carrier adapters), so there is no @Permissions decorator to
	// port; admin-only is the closest equivalent of "not part of the user API".
	wmsv1connect.SystemSettingServiceGetSystemSettingProcedure:  {constants.RoleAdmin},
	wmsv1connect.SystemSettingServiceSaveSystemSettingProcedure: {constants.RoleAdmin},
	// TruckService — any authenticated user (legacy TMS truck.controller.ts
	// declared @Permissions([]) on every endpoint, i.e. authenticated but not
	// permission-gated). There is no mobile truck controller in legacy TMS.
	wmsv1connect.TruckServiceListTrucksProcedure:       {},
	wmsv1connect.TruckServiceAllTrucksProcedure:        {},
	wmsv1connect.TruckServiceGetTruckProcedure:         {},
	wmsv1connect.TruckServiceGetTrucksByCodesProcedure: {},
	wmsv1connect.TruckServiceCreateTruckProcedure:      {},
	wmsv1connect.TruckServiceUpdateTruckProcedure:      {},
	wmsv1connect.TruckServiceDeleteTruckProcedure:      {},
	wmsv1connect.TruckServiceExportTrucksProcedure:     {},
	// DriverService — any authenticated user (legacy: every driver endpoint,
	// web and mobile, carried @Permissions([]) under @PartnerAuth/@MobileAuth,
	// i.e. a valid token and no permission code). Nothing here is public: a
	// driver record is personal data (phone, e-mail, citizen id, licence).
	// The Mobile* procedures resolve the record from the caller's own user id.
	wmsv1connect.DriverServiceListDriversProcedure:        {},
	wmsv1connect.DriverServiceExportDriversProcedure:      {},
	wmsv1connect.DriverServiceGetDriverProcedure:          {},
	wmsv1connect.DriverServiceCreateDriverProcedure:       {},
	wmsv1connect.DriverServiceUpdateDriverProcedure:       {},
	wmsv1connect.DriverServiceDeleteDriverProcedure:       {},
	wmsv1connect.DriverServiceMobileGetDriverProcedure:    {},
	wmsv1connect.DriverServiceMobileUpdateDriverProcedure: {},
	// UnitLoadService — any authenticated user
	wmsv1connect.UnitLoadServiceCreateUnitLoadsProcedure: {},
	wmsv1connect.UnitLoadServiceUpdateUnitLoadProcedure:  {},
	wmsv1connect.UnitLoadServiceDeleteUnitLoadProcedure:  {},
	wmsv1connect.UnitLoadServiceGetUnitLoadProcedure:     {},
	wmsv1connect.UnitLoadServiceListUnitLoadsProcedure:   {},
	// PointService — any authenticated user
	wmsv1connect.PointServiceListPointsProcedure:   {},
	wmsv1connect.PointServiceGetPointProcedure:     {},
	wmsv1connect.PointServiceCreatePointProcedure:  {},
	wmsv1connect.PointServiceUpdatePointProcedure:  {},
	wmsv1connect.PointServiceDeletePointProcedure:  {},
	wmsv1connect.PointServiceExportPointsProcedure: {},
	// InventoryService — read/calc-only, any authenticated user
	wmsv1connect.InventoryServiceWaitingImportProcedure:           {},
	wmsv1connect.InventoryServiceWaitingExportProcedure:           {},
	wmsv1connect.InventoryServiceAtPointProcedure:                 {},
	wmsv1connect.InventoryServiceTotalProcedure:                   {},
	wmsv1connect.InventoryServiceTransferRequestStockProcedure:    {},
	wmsv1connect.InventoryServiceAdjustRequestStockProcedure:      {},
	wmsv1connect.InventoryServiceRecommendPickupProcedure:         {},
	wmsv1connect.InventoryServiceRecommendPutawayByZoneProcedure:  {},
	wmsv1connect.InventoryServiceRecommendPicklistByZoneProcedure: {},
	// IamProjectionService — any authenticated user
	wmsv1connect.IamProjectionServiceListUserProjectionsProcedure:    {},
	wmsv1connect.IamProjectionServiceListRoleProjectionsProcedure:    {},
	wmsv1connect.IamProjectionServiceListCompanyProjectionsProcedure: {},
	// PartnerService — any authenticated user
	wmsv1connect.PartnerServiceListPartnersProcedure:   {},
	wmsv1connect.PartnerServiceGetPartnerProcedure:     {},
	wmsv1connect.PartnerServiceCreatePartnerProcedure:  {},
	wmsv1connect.PartnerServiceUpdatePartnerProcedure:  {},
	wmsv1connect.PartnerServiceDeletePartnerProcedure:  {},
	wmsv1connect.PartnerServiceExportPartnersProcedure: {},
	// CheckingService — RegisterDriver is PUBLIC; others require auth
	wmsv1connect.CheckingServiceRegisterDriverProcedure:  nil,
	wmsv1connect.CheckingServiceListCheckingsProcedure:   {},
	wmsv1connect.CheckingServiceGetCheckingProcedure:     {},
	wmsv1connect.CheckingServiceCreateCheckingProcedure:  {},
	wmsv1connect.CheckingServiceUpdateCheckingProcedure:  {},
	wmsv1connect.CheckingServiceDeleteCheckingProcedure:  {},
	wmsv1connect.CheckingServiceExportCheckingsProcedure: {},
	// AdjustRequestService — any authenticated user
	wmsv1connect.AdjustRequestServiceCreateAdjustRequestProcedure: {},
	wmsv1connect.AdjustRequestServiceListAdjustRequestsProcedure:  {},
	wmsv1connect.AdjustRequestServiceGetAdjustRequestProcedure:    {},
	// TransferRequestService — any authenticated user
	wmsv1connect.TransferRequestServiceCreateTransferRequestProcedure: {},
	wmsv1connect.TransferRequestServiceListTransferRequestsProcedure:  {},
	wmsv1connect.TransferRequestServiceGetTransferRequestProcedure:    {},

	// ReportService — read-only, any authenticated user
	wmsv1connect.ReportServiceOnHandProcedure:            {},
	wmsv1connect.ReportServiceOnHandExportProcedure:      {},
	wmsv1connect.ReportServiceSummaryProcedure:           {},
	wmsv1connect.ReportServiceSummaryExportProcedure:     {},
	wmsv1connect.ReportServiceTransactionProcedure:       {},
	wmsv1connect.ReportServiceExpiryDateProcedure:        {},
	wmsv1connect.ReportServiceExpiryDateExportProcedure:  {},
	wmsv1connect.ReportServiceItemHistoryProcedure:       {},
	wmsv1connect.ReportServiceItemHistoryExportProcedure: {},
	wmsv1connect.ReportServiceStockInOutProcedure:        {},
	wmsv1connect.ReportServiceStockInOutExportProcedure:  {},

	// InboundOrderService — any authenticated user. No CreateInboundOrder
	// procedure in this wave (created by the OMS→WMS Kafka consumer instead).
	wmsv1connect.InboundOrderServiceListInboundOrdersProcedure:     {},
	wmsv1connect.InboundOrderServiceExportInboundOrdersProcedure:   {},
	wmsv1connect.InboundOrderServiceCountInboundOrdersProcedure:    {},
	wmsv1connect.InboundOrderServiceFilteringOptionsProcedure:      {},
	wmsv1connect.InboundOrderServiceGetInboundOrderProcedure:       {},
	wmsv1connect.InboundOrderServiceGetInboundOrderDetailProcedure: {},
	wmsv1connect.InboundOrderServiceGetActivitiesProcedure:         {},
	wmsv1connect.InboundOrderServiceGetTrackingProcedure:           {},
	wmsv1connect.InboundOrderServiceAcceptInboundOrderProcedure:    {},
	wmsv1connect.InboundOrderServiceCancelInboundOrderProcedure:    {},
	wmsv1connect.InboundOrderServiceCompleteInboundOrderProcedure:  {},

	// OutboundOrderService — any authenticated user. No CreateOutboundOrder
	// procedure in this wave (created by the OMS→WMS Kafka consumer or via
	// CreateFromBatchOrder instead).
	wmsv1connect.OutboundOrderServiceListOutboundOrdersProcedure:   {},
	wmsv1connect.OutboundOrderServiceExportOutboundOrdersProcedure: {},
	wmsv1connect.OutboundOrderServiceGetOutboundOrderProcedure:     {},
	wmsv1connect.OutboundOrderServiceCountOutboundOrdersProcedure:  {},
	wmsv1connect.OutboundOrderServiceGetActivitiesProcedure:        {},
	wmsv1connect.OutboundOrderServiceFilteringOptionsProcedure:     {},
	wmsv1connect.OutboundOrderServiceAcceptOutboundOrderProcedure:  {},
	wmsv1connect.OutboundOrderServiceCancelOutboundOrderProcedure:  {},
	wmsv1connect.OutboundOrderServiceAllOutboundOrdersProcedure:    {},
	wmsv1connect.OutboundOrderServiceShippingCarriersProcedure:     {},
	wmsv1connect.OutboundOrderServiceGetTrackingProcedure:          {},
	wmsv1connect.OutboundOrderServiceCreateFromBatchOrderProcedure: {},
}

// buildAuthInterceptor returns a single ConnectRPC HandlerOption that delegates
// token validation to IAM's Authenticate RPC, then enforces proceduleRules.
func buildAuthInterceptor(iamClient iamv1connect.AuthServiceClient, iamSecret string) connect.HandlerOption {
	return connect.WithInterceptors(connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			perms, ok := proceduleRules[req.Spec().Procedure]
			if !ok {
				return nil, connect.NewError(connect.CodeUnimplemented, fmt.Errorf("auth: undeclared procedure %q", req.Spec().Procedure))
			}
			if perms == nil {
				return next(ctx, req)
			}

			authHeader := req.Header().Get("Authorization")
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
				return nil, connect.NewError(connect.CodeUnauthenticated, nil)
			}

			authReq := connect.NewRequest(&iamv1.AuthenticateRequest{AccessToken: parts[1]})
			authReq.Header().Set("secret-key", iamSecret)
			resp, err := iamClient.Authenticate(ctx, authReq)
			if err != nil {
				return nil, connect.NewError(connect.CodeUnauthenticated, nil)
			}

			r := resp.Msg
			ctx = cserver.SetAuthClaims(ctx, r.UserId, r.Jti, r.Role)
			ctx = cserver.SetOrgContext(ctx, r.OrgId, r.OrgCode, r.OrgRoles)

			if !roleAllowed(perms, r.Role) {
				return nil, connect.NewError(connect.CodePermissionDenied, nil)
			}

			return next(ctx, req)
		}
	}))
}

// roleAllowed reports whether a caller holding role may invoke a procedure with
// the given perms. An empty perms slice means "any authenticated caller";
// a non-empty slice requires role to be one of the listed roles.
func roleAllowed(perms []constants.Role, role string) bool {
	return len(perms) == 0 || slices.Contains(perms, constants.Role(role))
}
