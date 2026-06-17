package main

import (
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/constants"
	libjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

func makeToken(key []byte, kind, userID, role, orgID, orgCode string, orgRoles []string) string {
	cl := libjwt.Claims{
		Kind:     kind,
		Role:     role,
		OrgID:    orgID,
		OrgCode:  orgCode,
		OrgRoles: orgRoles,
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
		token := makeToken([]byte("other-secret"), "ACCESS", "u1", "", "", "", nil)
		cl, err := parseBearer(key, "Bearer "+token)
		assert.Error(t, err)
		assert.Nil(t, cl)
	})

	t.Run("return error when token kind is not ACCESS", func(t *testing.T) {
		token := makeToken(key, "REFRESH", "u1", "", "", "", nil)
		cl, err := parseBearer(key, "Bearer "+token)
		assert.Error(t, err)
		assert.Nil(t, cl)
	})

	t.Run("return claims when valid ACCESS token", func(t *testing.T) {
		token := makeToken(key, "ACCESS", "user-1", "INTERNAL_ADMIN", "org-1", "ORG001", []string{"MEMBER"})
		cl, err := parseBearer(key, "Bearer "+token)
		assert.Nil(t, err)
		assert.Equal(t, "user-1", cl.Subject)
		assert.Equal(t, "ACCESS", cl.Kind)
		assert.Equal(t, "INTERNAL_ADMIN", cl.Role)
		assert.Equal(t, "org-1", cl.OrgID)
		assert.Equal(t, "ORG001", cl.OrgCode)
		assert.Equal(t, []string{"MEMBER"}, cl.OrgRoles)
	})

	t.Run("return claims when bearer scheme is lowercase", func(t *testing.T) {
		token := makeToken(key, "ACCESS", "user-2", "", "", "", nil)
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

	knownRoles := map[constants.Role]bool{
		constants.RoleAdmin:     true,
		constants.RoleViewer:    true,
		constants.RoleOperator:  true,
		constants.RoleUser:      true,
		constants.SecretWeb:     true,
		constants.SecretService: true,
	}

	t.Run("all procedures use only known roles", func(t *testing.T) {
		for proc, perms := range proceduleRules {
			for _, r := range perms {
				assert.Truef(t, knownRoles[r], "procedure %s references unknown role %q", proc, r)
			}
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
