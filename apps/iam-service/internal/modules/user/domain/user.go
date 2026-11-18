package domain

import (
	"time"

	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

type UserRole string

const (
	RoleInternalAdmin    UserRole = "INTERNAL_ADMIN"
	RoleInternalViewer   UserRole = "INTERNAL_VIEWER"
	RoleInternalOperator UserRole = "INTERNAL_OPERATOR"
	RoleUser             UserRole = "USER"
)

func (r UserRole) String() string {
	return string(r)
}

type User struct {
	ID                 string
	Email              string
	Password           string // bcrypt hash
	Role               UserRole
	Name               string
	Salutation         string
	FirstName          string
	LastName           string
	AvatarURL          string
	LastLogin          *time.Time
	ChangePassRequired bool
	Locked             bool
	Activated          bool
	RefID              string
	RefDescription     string
	CreatedAt          time.Time
	UpdatedAt          *time.Time
	DeletedAt          *time.Time
	Version            int32
	CreatedByID        string
	UpdatedByID        string
}

func (u *User) IsActive() bool { return u.Activated && !u.Locked && u.DeletedAt == nil }

func New(email, hashedPassword, name, firstName, lastName string) User {
	now := time.Now().UTC()
	return User{
		ID:                 idutil.Uuidv7(),
		Email:              email,
		Password:           hashedPassword,
		Name:               name,
		FirstName:          firstName,
		LastName:           lastName,
		ChangePassRequired: true,
		Activated:          false,
		CreatedAt:          now,
	}
}

// Register builds a self-registered user: a regular USER, not yet activated,
// with no actor (created_by/updated_by stay NULL).
func Register(in CreateInput, hashedPassword string) User {
	u := New(in.Email, hashedPassword, in.Name, in.FirstName, in.LastName)
	u.Salutation = in.Salutation
	u.Role = RoleUser
	return u
}

// VerifyEmail activates the account through its own verification code; a
// second verification of an already-active account is rejected.
func (u *User) VerifyEmail() error {
	if u.Activated {
		return errs.NewConflictError("USER_ACCOUNT_ALREADY_ACTIVE", "account is already active", nil)
	}
	u.Activated = true
	return nil
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the UPDATE query.
func (u *User) MarkUpdated(actorID string) {
	now := time.Now().UTC()
	u.UpdatedAt = &now
	u.UpdatedByID = actorID
}

// Activate is the admin path: idempotent.
func (u *User) Activate() { u.Activated = true }

func (u *User) Block() { u.Locked = true }

func (u *User) Unlock() { u.Locked = false }

func (u *User) SoftDelete() {
	now := time.Now().UTC()
	u.DeletedAt = &now
}

// ResetPassword sets a new password via a reset code (no current password).
// newHash must already be hashed.
func (u *User) ResetPassword(newHash string) {
	u.Password = newHash
	u.ChangePassRequired = false
}

// ChangePassword replaces the password after verifying the current one.
// newHash must already be hashed; hashing stays with the caller so it runs
// once, not on every optimistic-lock retry.
func (u *User) ChangePassword(oldPassword, newHash string) error {
	if err := sharedcrypto.Verify(oldPassword, u.Password); err != nil {
		return errs.NewUnauthorizedError("USER_WRONG_PASSWORD", "current password is incorrect", nil)
	}
	u.Password = newHash
	u.ChangePassRequired = false
	return nil
}
