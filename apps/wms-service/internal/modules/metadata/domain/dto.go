package domain

import "time"

type CreateMetadataInput struct {
	OrgID    string
	Vi       string
	En       string
	Type     Type
	Abr      *string
	Priority *int32
	Group    *string
	Extra    *[]byte
}

type UpdateMetadataInput struct {
	ID       string
	OrgID    string
	Vi       string
	En       string
	Abr      *string
	Priority *int32
	Group    *string
	Extra    *[]byte
	Version  int32
}

type DeleteMetadataInput struct {
	ID      string
	OrgID   string
	Version int32
}

type ListMetadataInput struct {
	OrgID  string
	Search string
	Type   *Type
	Limit  int32
	Offset int32
}

type AllMetadataInput struct {
	OrgID  string
	Search string
	Type   *Type
}

type ResyncMetadataInput struct {
	OrgID string
}

type MetadataOutput struct {
	ID        string
	OrgID     string
	Vi        string
	En        string
	Type      string
	System    bool
	Abr       string
	Priority  int32
	Group     string
	No        int32
	Extra     []byte
	IsUsed    bool
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int32
}

func ToOutput(m *Metadata) *MetadataOutput {
	if m == nil {
		return nil
	}
	out := MetadataOutput{
		ID:        m.ID,
		OrgID:     m.OrgID,
		Vi:        m.Vi,
		En:        m.En,
		Type:      string(m.Type),
		System:    m.System,
		No:        m.No,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		Version:   m.Version,
	}
	if m.Abr != nil {
		out.Abr = *m.Abr
	}
	if m.Priority != nil {
		out.Priority = *m.Priority
	}
	if m.Group != nil {
		out.Group = *m.Group
	}
	if m.Extra != nil {
		out.Extra = *m.Extra
	}
	return &out
}
