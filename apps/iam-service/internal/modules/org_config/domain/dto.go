package domain

type SetOrgConfigInput struct {
	OrgID string
	KeyID string // config_keys.id UUID
	Value string
}

type ListOrgConfigsInput struct {
	OrgID *string
	KeyID *string // config_keys.id UUID
	Skip  int
	Limit int
}

type ListOrgConfigsResult struct {
	Items []OrgConfig
	Total int
}

type ListAllOrgConfigsInput struct {
	Skip  int
	Limit int
}

// OrgConfigEntry is the minimal config projection (no id/version/timestamps)
// returned by the all-orgs list endpoint used by the SDK poller.
type OrgConfigEntry struct {
	OrgID   string
	KeyName string
	Value   string
}

type ListAllOrgConfigsResult struct {
	Items []OrgConfigEntry
	Total int
}

type ConfigKeySummary struct {
	ID              string
	Name            string
	Description     *string
	TotalOrgConfigs int32
}

type ListConfigsInput struct {
	Skip  int
	Limit int
}

type ListConfigsResult struct {
	Items []ConfigKeySummary
	Total int
}
