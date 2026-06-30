package domain

import "time"

type CreateInput struct {
	Name        string
	AppID       string
	Description string
}

type UpdateInput struct {
	ID          string
	Name        string
	Description string
}

type RoleOutput struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	AppID       string    `json:"app_id"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func ToOutput(r *Role) *RoleOutput {
	return &RoleOutput{
		ID: r.ID, Name: r.Name, AppID: r.AppID, Description: r.Description,
		CreatedAt: r.CreatedAt,
	}
}
