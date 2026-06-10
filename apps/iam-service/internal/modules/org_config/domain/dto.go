package domain

type SetOrgConfigInput struct {
	OrgID string
	Key   string // config_keys.name slug
	Value string
}

type ListOrgConfigsInput struct {
	OrgID string
	Skip  int
	Limit int
}

type ListOrgConfigsResult struct {
	Items []OrgConfig
	Total int
}
