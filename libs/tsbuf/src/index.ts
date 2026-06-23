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
