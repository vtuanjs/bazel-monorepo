package domain

type UpdateFeatureFlagInput struct {
	ID            string
	Description   string
	Enabled       bool
	OrgPercentage int32
	UpdatedByID   string
}

type ListFeatureFlagsInput struct {
	Skip  int
	Limit int
}

type ListFeatureFlagsResult struct {
	Items []FeatureFlag
	Total int
}
