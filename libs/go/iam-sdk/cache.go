package iamsdk

// flag is the compact, proto-free representation kept in the cache. Only the
// fields the local evaluator needs are retained (no timestamps/description), to
// keep the in-memory footprint small.
//
// There is intentionally no "deleted" field: the IAM ListFeatureFlags query
// filters deleted_at IS NULL, so a flag's presence in the map means it is live.
// Absence therefore covers both "not found" and "deleted" — both evaluate to
// false.
type flag struct {
	id            string
	enabled       bool
	orgPercentage int32
	orgIDs        map[string]struct{} // explicit allowlist; nil when empty
}

// snapshot is an immutable view of all cached IAM data. The poller builds a
// fresh snapshot and swaps it in atomically; it is never mutated after publish,
// so readers can hold a pointer to it without locking.
type snapshot struct {
	flags   map[string]flag              // flagName -> flag
	configs map[string]map[string]string // orgID -> key -> value
}

func emptySnapshot() *snapshot {
	return &snapshot{
		flags:   map[string]flag{},
		configs: map[string]map[string]string{},
	}
}

// FlagView is a read-only projection of a cached flag, returned by Client.Flag.
type FlagView struct {
	ID            string
	Name          string
	Enabled       bool
	OrgPercentage int32
}
