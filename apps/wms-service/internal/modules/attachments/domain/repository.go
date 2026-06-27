//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock

package domain

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
)

// AttachmentRepository manages polymorphic file attachments.
type AttachmentRepository interface {
	// ReplaceAttachments replaces all attachments for (orgID, refID, refType) atomically.
	// It deletes existing rows, then inserts new ones with seq starting at 0.
	ReplaceAttachments(ctx context.Context, db database.DB, orgID, refID, refType string, items []AttachmentInput) ([]Attachment, error)
	ListAttachments(ctx context.Context, db database.DB, orgID, refID, refType string) ([]Attachment, error)
}

// AttachmentInput describes a single file to attach.
type AttachmentInput struct {
	URL      string
	Name     string
	FileType *string
	Size     *int64
}
