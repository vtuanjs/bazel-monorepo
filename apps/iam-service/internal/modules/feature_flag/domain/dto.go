package domain

type UpdateFeatureFlagInput struct {
	ID          string
	Description string
	Enabled     bool
	Inverse     bool
	// OrgIDs is the desired org membership. The usecase diffs it against the
	// flag's current orgs and adds/removes rows so they match this list.
	OrgIDs []string
}

type ListFeatureFlagsInput struct {
	Offset int
	Limit  int
}

type ListFeatureFlagsResult struct {
	Items []FeatureFlag
	Total int
}

type ListOrgsInput struct {
	FeatureFlagID string
	Offset        int
	Limit         int
}

type ListOrgsResult struct {
	Items []OrgOption
	Total int
}

type GetAllOrgsForFlagResult struct {
	Items []OrgItem
}
