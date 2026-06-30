package main

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"connectrpc.com/connect"
	gojwt "github.com/golang-jwt/jwt/v5"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/constants"
	cserver "github.com/vtuanjsorg/monorepo/libs/go/cserver"
	libjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	"github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1/iamv1connect"
)

// proceduleRules declares every gRPC procedure and its required access level.
//
//	nil              = unauthenticated (public)
//	[]Role{}         = valid JWT required
//	[]Role{...}      = valid JWT + all listed roles required
var proceduleRules = map[string][]constants.Role{
	// AuthService
	iamv1connect.AuthServiceLoginProcedure:         nil,
	iamv1connect.AuthServiceLoginByCodeProcedure:   nil,
	iamv1connect.AuthServiceDirectLoginProcedure:   nil,
	iamv1connect.AuthServiceGenerateTokenProcedure: nil,
	iamv1connect.AuthServiceExchangeTokenProcedure: nil,
	iamv1connect.AuthServiceAuthenticateProcedure: {
		constants.SecretService,
		constants.SecretWeb,
	},
	iamv1connect.AuthServiceLogoutProcedure: nil,
	// UserService
	iamv1connect.UserServiceRegisterUserProcedure:       nil,
	iamv1connect.UserServiceVerifyEmailProcedure:        nil,
	iamv1connect.UserServiceResendVerificationProcedure: nil,
	iamv1connect.UserServiceForgotPasswordProcedure:     nil,
	iamv1connect.UserServiceResetPasswordProcedure:      nil,
	iamv1connect.UserServiceGetCurrentUserProcedure:     {},
	iamv1connect.UserServiceGetUserProcedure:            {},
	iamv1connect.UserServiceListUsersProcedure:          {},
	iamv1connect.UserServiceActivateUserProcedure:       {},
	iamv1connect.UserServiceBlockUserProcedure:          {},
	iamv1connect.UserServiceUnlockUserProcedure:         {},
	iamv1connect.UserServiceChangePasswordProcedure:     {},
	// RoleService
	iamv1connect.RoleServiceCreateRoleProcedure: {},
	iamv1connect.RoleServiceDeleteRoleProcedure: {},
	iamv1connect.RoleServiceGetRoleProcedure:    {},
	iamv1connect.RoleServiceListRolesProcedure:  {},
	// OrganizationService
	iamv1connect.OrganizationServiceCreateOrganizationProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.OrganizationServiceGetOrganizationProcedure: {
		constants.RoleAdmin,
		constants.RoleViewer,
	},
	iamv1connect.OrganizationServiceListOrganizationsProcedure: {
		constants.RoleAdmin,
		constants.RoleViewer,
	},
	iamv1connect.OrganizationServiceUpdateOrganizationProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.OrganizationServiceDeleteOrganizationProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.OrganizationServiceListAppsProcedure: {
		constants.RoleAdmin,
		constants.RoleViewer,
	},
	iamv1connect.OrganizationServiceCreateOrgMemberProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.OrganizationServiceGetOrgMemberProcedure: {
		constants.RoleAdmin,
		constants.RoleViewer,
	},
	iamv1connect.OrganizationServiceListOrgMembersProcedure: {
		constants.RoleAdmin,
		constants.RoleViewer,
	},
	iamv1connect.OrganizationServiceUpdateOrgMemberProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.OrganizationServiceDeleteOrgMemberProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.OrganizationServiceCreateOrgRoleProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.OrganizationServiceGetOrgRoleProcedure: {
		constants.RoleAdmin,
		constants.RoleViewer,
	},
	iamv1connect.OrganizationServiceListOrgRolesProcedure: {
		constants.RoleAdmin,
		constants.RoleViewer,
	},
	iamv1connect.OrganizationServiceUpdateOrgRoleProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.OrganizationServiceDeleteOrgRoleProcedure: {
		constants.RoleAdmin,
	},
	// FeatureFlagService
	iamv1connect.FeatureFlagServiceAddFeatureFlagOrgsProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.FeatureFlagServiceRemoveFeatureFlagOrgsProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.FeatureFlagServiceUpdateFeatureFlagProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.FeatureFlagServiceGetFeatureFlagProcedure: {
		constants.RoleAdmin,
		constants.SecretWeb,
		constants.SecretService,
	},
	iamv1connect.FeatureFlagServiceListFeatureFlagsProcedure: {
		constants.RoleAdmin,
		constants.SecretWeb,
		constants.SecretService,
	},
	iamv1connect.FeatureFlagServiceIsFeatureEnabledProcedure: {
		constants.RoleAdmin,
		constants.SecretWeb,
		constants.SecretService,
	},
	iamv1connect.FeatureFlagServiceListOrgsProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.FeatureFlagServiceGetAllOrgsForFlagProcedure: {
		constants.RoleAdmin,
	},
	// OrgConfigService
	iamv1connect.OrgConfigServiceSetOrgConfigProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.OrgConfigServiceDeleteOrgConfigProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.OrgConfigServiceGetOrgConfigProcedure: {
		constants.RoleAdmin,
		constants.SecretWeb,
		constants.SecretService,
	},
	iamv1connect.OrgConfigServiceListOrgConfigsProcedure: {
		constants.RoleAdmin,
		constants.SecretWeb,
		constants.SecretService,
	},
	iamv1connect.OrgConfigServiceListAllOrgConfigsProcedure: {
		constants.RoleAdmin,
		constants.SecretWeb,
		constants.SecretService,
	},
	iamv1connect.OrgConfigServiceListConfigsProcedure: {
		constants.RoleAdmin,
	},
	iamv1connect.OrgConfigServiceGetConfigProcedure: {
		constants.RoleAdmin,
	},
	// RuleService — authoring (write + label reads) is admin-only; evaluation is
	// open to internal services and the web/service secret keys.
	iamv1connect.RuleServiceCreateRuleLabelProcedure:      {constants.RoleAdmin},
	iamv1connect.RuleServiceUpdateRuleLabelProcedure:      {constants.RoleAdmin},
	iamv1connect.RuleServiceDeleteRuleLabelProcedure:      {constants.RoleAdmin},
	iamv1connect.RuleServiceCreateRuleProcedure:           {constants.RoleAdmin},
	iamv1connect.RuleServiceUpdateRuleProcedure:           {constants.RoleAdmin},
	iamv1connect.RuleServiceDeleteRuleProcedure:           {constants.RoleAdmin},
	iamv1connect.RuleServiceCreateRuleLabelFieldProcedure: {constants.RoleAdmin},
	iamv1connect.RuleServiceUpdateRuleLabelFieldProcedure: {constants.RoleAdmin},
	iamv1connect.RuleServiceDeleteRuleLabelFieldProcedure: {constants.RoleAdmin},
	iamv1connect.RuleServiceGetRuleLabelProcedure: {
		constants.RoleAdmin,
		constants.RoleViewer,
	},
	iamv1connect.RuleServiceListRuleLabelsProcedure: {
		constants.RoleAdmin,
		constants.RoleViewer,
	},
	iamv1connect.RuleServiceListRulesProcedure: {
		constants.RoleAdmin,
		constants.RoleViewer,
	},
	iamv1connect.RuleServiceListRuleLabelFieldsProcedure: {
		constants.RoleAdmin,
		constants.RoleViewer,
	},
	iamv1connect.RuleServiceListFieldOperatorsProcedure: {
		constants.RoleAdmin,
		constants.RoleViewer,
	},
	iamv1connect.RuleServiceEvaluateLabelProcedure: {
		constants.RoleAdmin,
		constants.SecretWeb,
		constants.SecretService,
	},
}

// buildAuthInterceptor returns a single ConnectRPC HandlerOption that enforces
// auth and permissions for every procedure via proceduleRules.
// Procedures not declared in the map receive CodeUnimplemented at request time.
func buildAuthInterceptor(jwtSecret, secretWeb, secretService string) connect.HandlerOption {
	key := []byte(jwtSecret)
	return connect.WithInterceptors(connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			perms, ok := proceduleRules[req.Spec().Procedure]
			if !ok {
				return nil, connect.NewError(connect.CodeUnimplemented, fmt.Errorf("auth: undeclared procedure %q", req.Spec().Procedure))
			}
			if perms == nil {
				return next(ctx, req)
			}

			if sk := req.Header().Get("secret-key"); sk != "" {
				role, ok := resolveSecretRole(sk, secretWeb, secretService)
				if !ok {
					return nil, connect.NewError(connect.CodeUnauthenticated, nil)
				}
				if !slices.Contains(perms, role) {
					return nil, connect.NewError(connect.CodePermissionDenied, nil)
				}
				ctx = cserver.SetAuthClaims(ctx, "", "", string(role))
				return next(ctx, req)
			}

			cl, err := parseBearer(key, req.Header().Get("Authorization"))
			if err != nil {
				return nil, connect.NewError(connect.CodeUnauthenticated, nil)
			}

			ctx = cserver.SetAuthClaims(ctx, cl.Subject, cl.ID, cl.Role)
			ctx = cserver.SetOrgContext(ctx, cl.OrgID, cl.OrgCode, cl.OrgRoles)

			if !roleAllowed(perms, cl.Role) {
				return nil, connect.NewError(connect.CodePermissionDenied, nil)
			}

			return next(ctx, req)
		}
	}))
}

// roleAllowed reports whether a caller holding role may invoke a procedure with
// the given perms. An empty perms slice means "any valid JWT" (no specific role);
// a non-empty slice requires role to be one of the listed roles.
func roleAllowed(perms []constants.Role, role string) bool {
	return len(perms) == 0 || slices.Contains(perms, constants.Role(role))
}

// resolveSecretRole maps a presented secret-key header to its role. The web and
// service keys share one header; the server tells them apart by value. An empty
// configured key never matches, so an unset secret can't be impersonated.
func resolveSecretRole(sk, secretWeb, secretService string) (constants.Role, bool) {
	switch {
	case secretWeb != "" && sk == secretWeb:
		return constants.SecretWeb, true
	case secretService != "" && sk == secretService:
		return constants.SecretService, true
	default:
		return "", false
	}
}

func parseBearer(key []byte, authHeader string) (*libjwt.Claims, error) {
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return nil, fmt.Errorf("missing bearer token")
	}

	cl := &libjwt.Claims{}
	tok, err := gojwt.ParseWithClaims(parts[1], cl, func(t *gojwt.Token) (any, error) {
		if _, ok := t.Method.(*gojwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return key, nil
	})
	if err != nil || !tok.Valid || cl.Kind != "ACCESS" {
		return nil, fmt.Errorf("invalid token")
	}
	return cl, nil
}
