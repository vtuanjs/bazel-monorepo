package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

type ProductGroup struct {
	ID          string
	OrgID       string
	Name        string
	Code        string
	Remark      *string
	CreatedByID string
	UpdatedByID string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	Version     int32
}

func NewProductGroup(orgID, name, code, remark, actorID string) ProductGroup {
	var remarkPtr *string
	if remark != "" {
		remarkPtr = &remark
	}
	return ProductGroup{
		ID:          idutil.Uuidv7(),
		OrgID:       orgID,
		Name:        name,
		Code:        code,
		Remark:      remarkPtr,
		CreatedByID: actorID,
		UpdatedByID: actorID,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}

type CreateProductGroupInput struct {
	OrgID  string
	Name   string
	Remark string
}

type UpdateProductGroupInput struct {
	ID      string
	OrgID   string
	Name    string
	Remark  string
	Version int32
}

type DeleteProductGroupInput struct {
	ID      string
	OrgID   string
	Version int32
}

type ListProductGroupsInput struct {
	OrgID  string
	Limit  int32
	Offset int32
}

type ProductGroupOutput struct {
	ID        string
	OrgID     string
	Name      string
	Code      string
	Remark    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func ToProductGroupOutput(pg *ProductGroup) *ProductGroupOutput {
	if pg == nil {
		return nil
	}
	remark := ""
	if pg.Remark != nil {
		remark = *pg.Remark
	}
	return &ProductGroupOutput{
		ID:        pg.ID,
		OrgID:     pg.OrgID,
		Name:      pg.Name,
		Code:      pg.Code,
		Remark:    remark,
		CreatedAt: pg.CreatedAt,
		UpdatedAt: pg.UpdatedAt,
	}
}

// Update applies the editable fields from in. An empty remark clears it.
func (pg *ProductGroup) Update(in UpdateProductGroupInput) {
	pg.Name = in.Name
	if in.Remark != "" {
		pg.Remark = &in.Remark
	} else {
		pg.Remark = nil
	}
}

// SoftDelete marks the group deleted at now.
func (pg *ProductGroup) SoftDelete() {
	now := time.Now().UTC()
	pg.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (pg *ProductGroup) MarkUpdated(actorID string) {
	pg.UpdatedAt = time.Now().UTC()
	pg.UpdatedByID = actorID
}
