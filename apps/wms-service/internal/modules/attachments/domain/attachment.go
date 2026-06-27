package domain

import "time"

type Attachment struct {
	ID          string
	OrgID       string
	RefID       string
	RefType     string
	Seq         int
	URL         string
	Name        string
	FileType    *string
	Size        *int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CreatedByID *string
	UpdatedByID *string
	DeletedAt   *time.Time
	Version     int
}
