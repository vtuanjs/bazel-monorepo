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
	Role      *string
	Activated *bool
	Locked    *bool
	Search    *string
	Offset    int
	Limit     int
}

type UserOutput struct {
	ID                 string
	Email              string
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
}

func ToOutput(u *User) *UserOutput {
	return &UserOutput{
		ID:                 u.ID,
		Email:              u.Email,
		Role:               u.Role,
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

// CurrentUserOutput is the signed-in user plus, when an org was requested,
// that org and the user's roles in it.
type CurrentUserOutput struct {
	User     UserOutput
	Org      *OrgInfo // nil when no org was requested or it doesn't exist
	OrgRoles []OrgRoleInfo
}

type OrgInfo struct {
	ID      string
	Name    string
	Code    string
	LogoURL string
}

type OrgRoleInfo struct {
	ID   string
	Name string
}
