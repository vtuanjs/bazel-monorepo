package domain

import "time"

// Counter tracks a sequential code counter per (org, name) pair.
// current_val resets to 1 on a new calendar date.
type Counter struct {
	OrgID      string
	Name       string
	LastDate   time.Time
	CurrentVal int
	UpdatedAt  time.Time
}
