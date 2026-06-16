package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

type User struct {
	ID                 string
	Email              string
	Password           string // bcrypt hash
	Role               *string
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
