package main

import (
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/constants"
	"github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1/iamv1connect"
	libjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

func makeToken(key []byte, kind, userID, role, orgID, orgCode, orgRole string) string {
	cl := libjwt.Claims{
		Kind:    kind,
		Role:    role,
		OrgID:   orgID,
		OrgCode: orgCode,
		OrgRole: orgRole,
		RegisteredClaims: gojwt.RegisteredClaims{
			Subject:   userID,
			ID:        "jti-test",
			ExpiresAt: gojwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	tok, _ := gojwt.NewWithClaims(gojwt.SigningMethodHS256, cl).SignedString(key)
	return tok
}

func TestParseBearer(t *testing.T) {
	t.Parallel()
	key := []byte("test-secret")

	t.Run("return error when auth header is empty", func(t *testing.T) {
		cl, err := parseBearer(key, "")
		assert.Error(t, err)
		assert.Nil(t, cl)
	})

	t.Run("return error when scheme is not Bearer", func(t *testing.T) {
		cl, err := parseBearer(key, "Basic dXNlcjpwYXNz")
		assert.Error(t, err)
		assert.Nil(t, cl)
	})

	t.Run("return error when token is malformed", func(t *testing.T) {
		cl, err := parseBearer(key, "Bearer not-a-jwt")
		assert.Error(t, err)
		assert.Nil(t, cl)
	})

	t.Run("return error when token is signed with wrong key", func(t *testing.T) {
		token := makeToken([]byte("other-secret"), "ACCESS", "u1", "", "", "", "")
		cl, err := parseBearer(key, "Bearer "+token)
		assert.Error(t, err)
		assert.Nil(t, cl)
	})

	t.Run("return error when token kind is not ACCESS", func(t *testing.T) {
		token := makeToken(key, "REFRESH", "u1", "", "", "", "")
		cl, err := parseBearer(key, "Bearer "+token)
		assert.Error(t, err)
		assert.Nil(t, cl)
	})

	t.Run("return claims when valid ACCESS token", func(t *testing.T) {
		token := makeToken(key, "ACCESS", "user-1", "INTERNAL_ADMIN", "org-1", "ORG001", "MEMBER")
		cl, err := parseBearer(key, "Bearer "+token)
		assert.Nil(t, err)
		assert.Equal(t, "user-1", cl.Subject)
		assert.Equal(t, "ACCESS", cl.Kind)
		assert.Equal(t, "INTERNAL_ADMIN", cl.Role)
		assert.Equal(t, "org-1", cl.OrgID)
		assert.Equal(t, "ORG001", cl.OrgCode)
		assert.Equal(t, "MEMBER", cl.OrgRole)
	})

	t.Run("return claims when bearer scheme is lowercase", func(t *testing.T) {
		token := makeToken(key, "ACCESS", "user-2", "", "", "", "")
		cl, err := parseBearer(key, "bearer "+token)
		assert.Nil(t, err)
		assert.Equal(t, "user-2", cl.Subject)
	})
}

func TestRoleAllowed(t *testing.T) {
	t.Parallel()

	t.Run("allow any role when perms is empty (valid JWT only)", func(t *testing.T) {
		assert.True(t, roleAllowed([]constants.Role{}, string(constants.RoleUser)))
	})

	t.Run("allow even an empty role when perms is empty", func(t *testing.T) {
		assert.True(t, roleAllowed([]constants.Role{}, ""))
	})

	t.Run("allow when role is one of the listed roles", func(t *testing.T) {
		assert.True(t, roleAllowed([]constants.Role{constants.RoleAdmin, constants.RoleViewer}, string(constants.RoleViewer)))
	})

	t.Run("deny when role is not one of the listed roles", func(t *testing.T) {
		assert.False(t, roleAllowed([]constants.Role{constants.RoleAdmin}, string(constants.RoleUser)))
	})

	t.Run("deny when role is empty but a specific role is required", func(t *testing.T) {
		assert.False(t, roleAllowed([]constants.Role{constants.RoleAdmin}, ""))
	})
}

func TestProceduleRules(t *testing.T) {
	t.Parallel()

	t.Run("auth service procedures are public", func(t *testing.T) {
		for _, proc := range []string{
			iamv1connect.AuthServiceLoginProcedure,
			iamv1connect.AuthServiceLoginByCodeProcedure,
			iamv1connect.AuthServiceDirectLoginProcedure,
			iamv1connect.AuthServiceGenerateTokenProcedure,
			iamv1connect.AuthServiceExchangeTokenProcedure,
			iamv1connect.AuthServiceLogoutProcedure,
		} {
			perms, ok := proceduleRules[proc]
			assert.True(t, ok, "procedure %s not declared", proc)
			assert.Nil(t, perms, "procedure %s should be public", proc)
		}
	})

	t.Run("user registration and password procedures are public", func(t *testing.T) {
		for _, proc := range []string{
			iamv1connect.UserServiceRegisterUserProcedure,
			iamv1connect.UserServiceVerifyEmailProcedure,
			iamv1connect.UserServiceResendVerificationProcedure,
			iamv1connect.UserServiceForgotPasswordProcedure,
			iamv1connect.UserServiceResetPasswordProcedure,
		} {
			perms, ok := proceduleRules[proc]
			assert.True(t, ok, "procedure %s not declared", proc)
			assert.Nil(t, perms, "procedure %s should be public", proc)
		}
	})

	t.Run("health check is public", func(t *testing.T) {
		perms, ok := proceduleRules[iamv1connect.HealthServiceCheckProcedure]
		assert.True(t, ok)
		assert.Nil(t, perms)
	})

	t.Run("user management procedures require valid JWT", func(t *testing.T) {
		for _, proc := range []string{
			iamv1connect.UserServiceGetCurrentUserProcedure,
			iamv1connect.UserServiceGetUserProcedure,
			iamv1connect.UserServiceListUsersProcedure,
			iamv1connect.UserServiceActivateUserProcedure,
			iamv1connect.UserServiceBlockUserProcedure,
			iamv1connect.UserServiceUnlockUserProcedure,
			iamv1connect.UserServiceChangePasswordProcedure,
		} {
			perms, ok := proceduleRules[proc]
			assert.True(t, ok, "procedure %s not declared", proc)
			assert.NotNil(t, perms, "procedure %s should require auth", proc)
			assert.Empty(t, perms, "procedure %s should not require a specific role", proc)
		}
	})

	t.Run("role service procedures require valid JWT", func(t *testing.T) {
		for _, proc := range []string{
			iamv1connect.RoleServiceCreateRoleProcedure,
			iamv1connect.RoleServiceDeleteRoleProcedure,
			iamv1connect.RoleServiceGetRoleProcedure,
			iamv1connect.RoleServiceListRolesProcedure,
		} {
			perms, ok := proceduleRules[proc]
			assert.True(t, ok, "procedure %s not declared", proc)
			assert.NotNil(t, perms, "procedure %s should require auth", proc)
			assert.Empty(t, perms, "procedure %s should not require a specific role", proc)
		}
	})

	t.Run("organization write procedures require admin role only", func(t *testing.T) {
		for _, proc := range []string{
			iamv1connect.OrganizationServiceCreateOrganizationProcedure,
			iamv1connect.OrganizationServiceUpdateOrganizationProcedure,
			iamv1connect.OrganizationServiceDeleteOrganizationProcedure,
			iamv1connect.OrganizationServiceCreateOrgMemberProcedure,
			iamv1connect.OrganizationServiceUpdateOrgMemberProcedure,
			iamv1connect.OrganizationServiceDeleteOrgMemberProcedure,
			iamv1connect.OrganizationServiceCreateOrgRoleProcedure,
			iamv1connect.OrganizationServiceUpdateOrgRoleProcedure,
			iamv1connect.OrganizationServiceDeleteOrgRoleProcedure,
		} {
			perms, ok := proceduleRules[proc]
			assert.True(t, ok, "procedure %s not declared", proc)
			assert.Equal(t, []constants.Role{constants.RoleAdmin}, perms, "procedure %s should require admin only", proc)
		}
	})

	t.Run("organization read procedures allow admin and viewer", func(t *testing.T) {
		for _, proc := range []string{
			iamv1connect.OrganizationServiceGetOrganizationProcedure,
			iamv1connect.OrganizationServiceListOrganizationsProcedure,
			iamv1connect.OrganizationServiceGetOrgMemberProcedure,
			iamv1connect.OrganizationServiceListOrgMembersProcedure,
			iamv1connect.OrganizationServiceGetOrgRoleProcedure,
			iamv1connect.OrganizationServiceListOrgRolesProcedure,
		} {
			perms, ok := proceduleRules[proc]
			assert.True(t, ok, "procedure %s not declared", proc)
			assert.Equal(t, []constants.Role{constants.RoleAdmin, constants.RoleViewer}, perms, "procedure %s should allow admin and viewer", proc)
		}
	})

	t.Run("feature flag admin procedures require admin role only", func(t *testing.T) {
		for _, proc := range []string{
			iamv1connect.FeatureFlagServiceAddFeatureFlagOrgsProcedure,
			iamv1connect.FeatureFlagServiceRemoveFeatureFlagOrgsProcedure,
			iamv1connect.FeatureFlagServiceUpdateFeatureFlagProcedure,
		} {
			perms, ok := proceduleRules[proc]
			assert.True(t, ok, "procedure %s not declared", proc)
			assert.Equal(t, []constants.Role{constants.RoleAdmin}, perms, "procedure %s should require admin only", proc)
		}
	})

	t.Run("feature flag read procedures allow admin, secret web or secret service role", func(t *testing.T) {
		for _, proc := range []string{
			iamv1connect.FeatureFlagServiceGetFeatureFlagProcedure,
			iamv1connect.FeatureFlagServiceListFeatureFlagsProcedure,
			iamv1connect.FeatureFlagServiceIsFeatureEnabledProcedure,
		} {
			perms, ok := proceduleRules[proc]
			assert.True(t, ok, "procedure %s not declared", proc)
			assert.Equal(t, []constants.Role{constants.RoleAdmin, constants.SecretWeb, constants.SecretService}, perms, "procedure %s should allow admin, secret web or secret service role", proc)
		}
	})

	t.Run("org config write procedures require admin role only", func(t *testing.T) {
		for _, proc := range []string{
			iamv1connect.OrgConfigServiceSetOrgConfigProcedure,
			iamv1connect.OrgConfigServiceDeleteOrgConfigProcedure,
		} {
			perms, ok := proceduleRules[proc]
			assert.True(t, ok, "procedure %s not declared", proc)
			assert.Equal(t, []constants.Role{constants.RoleAdmin}, perms, "procedure %s should require admin only", proc)
		}
	})

	t.Run("org config read procedures allow secret web or secret service role", func(t *testing.T) {
		for _, proc := range []string{
			iamv1connect.OrgConfigServiceGetOrgConfigProcedure,
			iamv1connect.OrgConfigServiceListOrgConfigsProcedure,
			iamv1connect.OrgConfigServiceListAllOrgConfigsProcedure,
		} {
			perms, ok := proceduleRules[proc]
			assert.True(t, ok, "procedure %s not declared", proc)
			assert.Equal(t, []constants.Role{constants.SecretWeb, constants.SecretService}, perms, "procedure %s should allow secret web or secret service role", proc)
		}
	})
}

func TestResolveSecretRole(t *testing.T) {
	t.Parallel()

	t.Run("return secret web role when key matches web secret", func(t *testing.T) {
		role, ok := resolveSecretRole("web-key", "web-key", "service-key")
		assert.True(t, ok)
		assert.Equal(t, constants.SecretWeb, role)
	})

	t.Run("return secret service role when key matches service secret", func(t *testing.T) {
		role, ok := resolveSecretRole("service-key", "web-key", "service-key")
		assert.True(t, ok)
		assert.Equal(t, constants.SecretService, role)
	})

	t.Run("return false when key matches neither secret", func(t *testing.T) {
		role, ok := resolveSecretRole("other-key", "web-key", "service-key")
		assert.False(t, ok)
		assert.Empty(t, role)
	})

	t.Run("return false when key is empty and web secret is unset", func(t *testing.T) {
		role, ok := resolveSecretRole("", "", "service-key")
		assert.False(t, ok)
		assert.Empty(t, role)
	})

	t.Run("prefer web role when both secrets share the same value", func(t *testing.T) {
		role, ok := resolveSecretRole("same", "same", "same")
		assert.True(t, ok)
		assert.Equal(t, constants.SecretWeb, role)
	})
}
