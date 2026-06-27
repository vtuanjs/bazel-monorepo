package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
)

type CreateCheckingInput struct {
	OrgID        string
	VehiclePlate string
	DriverName   string
	DriverPhone  string
	DriverIDNo   string
	ScheduledAt  *time.Time
	Remark       string
	Attachments  []domain.AttachmentInput
}

type RegisterDriverInput struct {
	OrgID        string
	VehiclePlate string
	DriverName   string
	DriverPhone  string
	DriverIDNo   string
	ScheduledAt  *time.Time
}

type UpdateCheckingInput struct {
	ID           string
	OrgID        string
	Status       CheckingStatus
	VehiclePlate string
	DriverName   string
	DriverPhone  string
	DriverIDNo   string
	ScheduledAt  *time.Time
	CheckedAt    *time.Time
	Remark       string
	Attachments  []domain.AttachmentInput
	Version      int32
}

type DeleteCheckingInput struct {
	ID      string
	OrgID   string
	Version int32
}

type ListCheckingsInput struct {
	OrgID  string
	Limit  int32
	Offset int32
}

type CheckingOutput struct {
	ID           string
	OrgID        string
	Code         string
	Status       CheckingStatus
	VehiclePlate string
	DriverName   string
	DriverPhone  string
	DriverIDNo   string
	ScheduledAt  *time.Time
	CheckedAt    *time.Time
	Remark       string
	Attachments  []domain.Attachment
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func ToOutput(c *Checking) *CheckingOutput {
	if c == nil {
		return nil
	}
	return &CheckingOutput{
		ID:           c.ID,
		OrgID:        c.OrgID,
		Code:         c.Code,
		Status:       c.Status,
		VehiclePlate: derefStr(c.VehiclePlate),
		DriverName:   derefStr(c.DriverName),
		DriverPhone:  derefStr(c.DriverPhone),
		DriverIDNo:   derefStr(c.DriverIDNo),
		ScheduledAt:  c.ScheduledAt,
		CheckedAt:    c.CheckedAt,
		Remark:       derefStr(c.Remark),
		CreatedAt:    c.CreatedAt,
		UpdatedAt:    c.UpdatedAt,
	}
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
