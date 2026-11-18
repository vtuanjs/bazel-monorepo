package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("return user with generated ID and not activated", func(t *testing.T) {
		u := New("alice@example.com", "hashed-pass", "Alice", "Alice", "Smith")
		assert.NotEmpty(t, u.ID)
		assert.Equal(t, "alice@example.com", u.Email)
		assert.Equal(t, "hashed-pass", u.Password)
		assert.Equal(t, "Alice", u.Name)
		assert.False(t, u.Activated)
		assert.True(t, u.ChangePassRequired)
	})
}

func TestUser_IsActive(t *testing.T) {
	t.Parallel()

	t.Run("return true when activated and not locked and not deleted", func(t *testing.T) {
		u := &User{Activated: true, Locked: false}
		assert.True(t, u.IsActive())
	})

	t.Run("return false when not activated", func(t *testing.T) {
		u := &User{Activated: false, Locked: false}
		assert.False(t, u.IsActive())
	})

	t.Run("return false when locked", func(t *testing.T) {
		u := &User{Activated: true, Locked: true}
		assert.False(t, u.IsActive())
	})

	t.Run("return false when deleted", func(t *testing.T) {
		now := time.Now()
		u := &User{Activated: true, Locked: false, DeletedAt: &now}
		assert.False(t, u.IsActive())
	})
}

func TestToOutput(t *testing.T) {
	t.Parallel()

	t.Run("map all user fields to output", func(t *testing.T) {
		role := RoleInternalAdmin
		u := &User{
			ID: "u1", Email: "bob@example.com", Role: role,
			Name: "Bob", Activated: true, Locked: false,
		}
		out := ToOutput(u)
		assert.Equal(t, "u1", out.ID)
		assert.Equal(t, "bob@example.com", out.Email)
		assert.Equal(t, role, out.Role)
		assert.Equal(t, "Bob", out.Name)
		assert.True(t, out.Activated)
		assert.False(t, out.Locked)
	})
}

func TestRegister(t *testing.T) {
	t.Parallel()

	t.Run("return USER role with salutation and no actor when self-registering", func(t *testing.T) {
		in := CreateInput{Email: "a@example.com", Name: "A", Salutation: "Mr", FirstName: "F", LastName: "L"}
		u := Register(in, "hashed")
		assert.Equal(t, RoleUser, u.Role)
		assert.Equal(t, "Mr", u.Salutation)
		assert.Equal(t, "hashed", u.Password)
		assert.Equal(t, "a@example.com", u.Email)
		assert.False(t, u.Activated)
		assert.Empty(t, u.CreatedByID)
		assert.Empty(t, u.UpdatedByID)
	})
}

func TestUser_VerifyEmail(t *testing.T) {
	t.Parallel()

	t.Run("return nil and activate when account is not active", func(t *testing.T) {
		u := &User{}
		err := u.VerifyEmail()
		assert.NoError(t, err)
		assert.True(t, u.Activated)
	})

	t.Run("return conflict when account is already active", func(t *testing.T) {
		u := &User{Activated: true}
		err := u.VerifyEmail()
		assert.True(t, errs.IsKey(err, "USER_ACCOUNT_ALREADY_ACTIVE"))
	})
}

func TestUser_AdminStateChanges(t *testing.T) {
	t.Parallel()

	t.Run("activate only sets activated", func(t *testing.T) {
		u := &User{}
		u.Activate()
		assert.True(t, u.Activated)
		assert.Empty(t, u.UpdatedByID)
		assert.Nil(t, u.UpdatedAt)
	})

	t.Run("block only sets locked", func(t *testing.T) {
		u := &User{}
		u.Block()
		assert.True(t, u.Locked)
		assert.Empty(t, u.UpdatedByID)
	})

	t.Run("unlock only clears locked", func(t *testing.T) {
		u := &User{Locked: true}
		u.Unlock()
		assert.False(t, u.Locked)
		assert.Empty(t, u.UpdatedByID)
	})

	t.Run("soft delete at now", func(t *testing.T) {
		u := &User{}
		u.SoftDelete()
		if assert.NotNil(t, u.DeletedAt) {
			assert.WithinDuration(t, time.Now(), *u.DeletedAt, time.Second)
		}
		assert.Empty(t, u.UpdatedByID)
	})
}

func TestUser_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		u := &User{Version: 3}
		u.MarkUpdated("admin")
		assert.Equal(t, "admin", u.UpdatedByID)
		if assert.NotNil(t, u.UpdatedAt) {
			assert.WithinDuration(t, time.Now(), *u.UpdatedAt, time.Second)
			assert.Equal(t, time.UTC, u.UpdatedAt.Location())
		}
		assert.Equal(t, int32(3), u.Version)
	})
}

func TestUser_ResetPassword(t *testing.T) {
	t.Parallel()

	t.Run("set new hash and clear change-password flag", func(t *testing.T) {
		u := &User{Password: "old", ChangePassRequired: true}
		u.ResetPassword("new-hash")
		assert.Equal(t, "new-hash", u.Password)
		assert.False(t, u.ChangePassRequired)
	})
}

func TestUser_ChangePassword(t *testing.T) {
	t.Parallel()

	oldHash, err := sharedcrypto.Hash("old-pass")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("return nil and set new hash when old password matches", func(t *testing.T) {
		u := &User{Password: oldHash, ChangePassRequired: true}
		err := u.ChangePassword("old-pass", "new-hash")
		assert.NoError(t, err)
		assert.Equal(t, "new-hash", u.Password)
		assert.False(t, u.ChangePassRequired)
	})

	t.Run("return unauthorized and keep password when old password is wrong", func(t *testing.T) {
		u := &User{Password: oldHash, ChangePassRequired: true}
		err := u.ChangePassword("wrong", "new-hash")
		assert.True(t, errs.IsKey(err, "USER_WRONG_PASSWORD"))
		assert.Equal(t, oldHash, u.Password)
		assert.True(t, u.ChangePassRequired)
	})
}
