package domain

import "time"

type CreateInput struct {
	Name        string
	Description string
	Permissions []string
}

type RoleOutput struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Permissions []PermissionOutput `json:"permissions"`
	CreatedAt   time.Time          `json:"created_at"`
}

type PermissionOutput struct {
	ID     uint   `json:"id"`
	Action string `json:"action"`
}

func ToOutput(r *Role) *RoleOutput {
	perms := make([]PermissionOutput, len(r.Permissions))
	for i, p := range r.Permissions {
		perms[i] = PermissionOutput{ID: p.ID, Action: p.Action}
	}
	return &RoleOutput{
		ID: r.ID, Name: r.Name, Description: r.Description,
		Permissions: perms, CreatedAt: r.CreatedAt,
	}
}
