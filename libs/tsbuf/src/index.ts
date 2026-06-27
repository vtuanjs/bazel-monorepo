// Connect transport factory — consumers create a client transport once and
// pass it to the QueryClient / connect-query's TransportProvider.
export { createConnectTransport } from "@connectrpc/connect-web";

// ---- Generated message + service types (protobuf-es v2) ----
export * from "./gen/iam/v1/auth_pb";
export * from "./gen/iam/v1/common_pb";
export * from "./gen/iam/v1/feature_flag_pb";
export * from "./gen/iam/v1/health_pb";
export * from "./gen/iam/v1/org_config_pb";
export * from "./gen/iam/v1/organization_pb";
export * from "./gen/iam/v1/role_pb";
export * from "./gen/iam/v1/rule_pb";
export * from "./gen/iam/v1/user_pb";
export * from "./gen/shared/v1/pagination_pb";

// ---- Generated Connect-Query helpers, namespaced per service ----
// Usage: import { UserQuery } from "@vtuanjsorg/api-client";
//        useQuery(UserQuery.getUser, { id })
export * as AuthQuery from "./gen/iam/v1/auth-AuthService_connectquery";
export * as FeatureFlagQuery from "./gen/iam/v1/feature_flag-FeatureFlagService_connectquery";
export * as HealthQuery from "./gen/iam/v1/health-HealthService_connectquery";
export * as OrgConfigQuery from "./gen/iam/v1/org_config-OrgConfigService_connectquery";
export * as OrganizationQuery from "./gen/iam/v1/organization-OrganizationService_connectquery";
export * as RoleQuery from "./gen/iam/v1/role-RoleService_connectquery";
export * as RuleQuery from "./gen/iam/v1/rule-RuleService_connectquery";
export * as UserQuery from "./gen/iam/v1/user-UserService_connectquery";

// ---- WMS: generated message types ----
// One service per proto file after the product/warehouse merges.
// warehouse_pb contains: WarehouseService + Warehouse, WarehouseZone, WarehouseLocation + req/resp.
// product_pb contains: ProductService + Product, ProductGroup + req/resp.
export * from "./gen/wms/v1/warehouse_pb";
export * from "./gen/wms/v1/product_pb";
export * from "./gen/wms/v1/partner_pb";
export * from "./gen/wms/v1/checking_pb";
export * from "./gen/wms/v1/iam_projection_pb";
export * from "./gen/wms/v1/label_pb";
export * from "./gen/wms/v1/point_pb";
export * from "./gen/wms/v1/storage_pb";
export * from "./gen/wms/v1/unit_load_pb";
export * from "./gen/wms/v1/common_pb";
// Note: wms/v1/health_pb is intentionally not re-exported — its HealthService/Check* types
// collide with iam/v1/health_pb. Use HealthQuery (iam) for health checks.

// ---- WMS: generated Connect-Query helpers, namespaced per service ----
// ProductGroup* RPCs are merged into ProductService; WarehouseZone*/WarehouseLocation* into WarehouseService.
// The *Query aliases below are kept for call-site compatibility but all resolve to the merged service.
export * as WarehouseQuery from "./gen/wms/v1/warehouse-WarehouseService_connectquery";
export * as WarehouseZoneQuery from "./gen/wms/v1/warehouse-WarehouseService_connectquery";
export * as WarehouseLocationQuery from "./gen/wms/v1/warehouse-WarehouseService_connectquery";
export * as ProductQuery from "./gen/wms/v1/product-ProductService_connectquery";
export * as ProductGroupQuery from "./gen/wms/v1/product-ProductService_connectquery";
export * as PartnerQuery from "./gen/wms/v1/partner-PartnerService_connectquery";
export * as CheckingQuery from "./gen/wms/v1/checking-CheckingService_connectquery";
export * as IamProjectionQuery from "./gen/wms/v1/iam_projection-IamProjectionService_connectquery";
export * as LabelQuery from "./gen/wms/v1/label-LabelService_connectquery";
export * as PointQuery from "./gen/wms/v1/point-PointService_connectquery";
export * as StorageQuery from "./gen/wms/v1/storage-StorageService_connectquery";
export * as UnitLoadQuery from "./gen/wms/v1/unit_load-UnitLoadService_connectquery";
