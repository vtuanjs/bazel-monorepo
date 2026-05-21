package domain

import "time"

type CreateInput struct {
	Email     string
	Password  string
	FirstName string
	LastName  string
}

type UpdateInput struct {
	FirstName string
	LastName  string
}

type ListInput struct {
	Status string
	Page   int
	Limit  int
}

type AssignRoleInput struct {
	UserID string
	RoleID string
}

type UserOutput struct {
	ID        string       `json:"id"`
	Email     string       `json:"email"`
	FirstName string       `json:"first_name"`
	LastName  string       `json:"last_name"`
	FullName  string       `json:"full_name"`
	Status    string       `json:"status"`
	Roles     []RoleOutput `json:"roles"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

type RoleOutput struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func ToOutput(u *User) *UserOutput {
	roles := make([]RoleOutput, len(u.Roles))
	for i, r := range u.Roles {
		roles[i] = RoleOutput{ID: r.ID, Name: r.Name}
	}
	return &UserOutput{
		ID: u.ID, Email: u.Email,
		FirstName: u.FirstName, LastName: u.LastName, FullName: u.FullName(),
		Status: string(u.Status), Roles: roles,
		CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt,
	}
}

type UserAuth struct {
	ID        string
	Password  string
	IsActive  bool
	RoleNames []string
}

type ListParams struct {
	Status *Status
	Page   int
	Limit  int
}
