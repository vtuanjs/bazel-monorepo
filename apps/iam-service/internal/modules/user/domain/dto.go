package domain

import "time"

type CreateInput struct {
	Email      string
	Password   string
	Name       string
	Salutation string
	FirstName  string
	LastName   string
}

type UpdateInput struct {
	Name       string
	Salutation string
	FirstName  string
	LastName   string
	AvatarURL  string
}

type ListInput struct {
	IsInternal *bool
	Activated  *bool
	Locked     *bool
	Skip       int
	Limit      int
}

type UserOutput struct {
	ID                 string
	Email              string
	IsInternal         bool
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
}

func ToOutput(u *User) *UserOutput {
	return &UserOutput{
		ID:                 u.ID,
		Email:              u.Email,
		IsInternal:         u.IsInternal,
		Name:               u.Name,
		Salutation:         u.Salutation,
		FirstName:          u.FirstName,
		LastName:           u.LastName,
		AvatarURL:          u.AvatarURL,
		LastLogin:          u.LastLogin,
		ChangePassRequired: u.ChangePassRequired,
		Locked:             u.Locked,
		Activated:          u.Activated,
		RefID:              u.RefID,
		RefDescription:     u.RefDescription,
		CreatedAt:          u.CreatedAt,
		UpdatedAt:          u.UpdatedAt,
	}
}

type ListParams struct {
	IsInternal *bool
	Activated  *bool
	Locked     *bool
	Skip       int
	Limit      int
}
