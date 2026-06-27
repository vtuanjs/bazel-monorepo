package domain

import "time"

type CreatePointInput struct {
	OrgID     string
	Name      string
	Latitude  *float64
	Longitude *float64
	Address   *string
	Remark    *string
}

type UpdatePointInput struct {
	ID        string
	OrgID     string
	Name      string
	Latitude  *float64
	Longitude *float64
	Address   *string
	Remark    *string
	Version   int32
}

type DeletePointInput struct {
	ID      string
	OrgID   string
	Version int32
}

type ListPointsInput struct {
	OrgID  string
	Limit  int32
	Offset int32
}

type PointOutput struct {
	ID        string
	OrgID     string
	Name      string
	Code      string
	Latitude  float64
	Longitude float64
	Address   string
	Remark    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func ToOutput(p *Point) *PointOutput {
	if p == nil {
		return nil
	}
	out := &PointOutput{
		ID:        p.ID,
		OrgID:     p.OrgID,
		Name:      p.Name,
		Code:      p.Code,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
	if p.Latitude != nil {
		out.Latitude = *p.Latitude
	}
	if p.Longitude != nil {
		out.Longitude = *p.Longitude
	}
	if p.Address != nil {
		out.Address = *p.Address
	}
	if p.Remark != nil {
		out.Remark = *p.Remark
	}
	return out
}
