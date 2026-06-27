package domain

import "time"

type CreateLabelInput struct {
	OrgID  string
	Name   string
	Color  *string
	Remark *string
}

type UpdateLabelInput struct {
	ID      string
	OrgID   string
	Name    string
	Color   *string
	Remark  *string
	Version int32
}

type DeleteLabelInput struct {
	ID      string
	OrgID   string
	Version int32
}

type ListLabelsInput struct {
	OrgID  string
	Limit  int32
	Offset int32
}

type LabelOutput struct {
	ID        string
	OrgID     string
	Name      string
	Code      string
	Color     string
	Remark    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func ToOutput(l *Label) *LabelOutput {
	if l == nil {
		return nil
	}
	color := ""
	if l.Color != nil {
		color = *l.Color
	}
	remark := ""
	if l.Remark != nil {
		remark = *l.Remark
	}
	return &LabelOutput{
		ID:        l.ID,
		OrgID:     l.OrgID,
		Name:      l.Name,
		Code:      l.Code,
		Color:     color,
		Remark:    remark,
		CreatedAt: l.CreatedAt,
		UpdatedAt: l.UpdatedAt,
	}
}
