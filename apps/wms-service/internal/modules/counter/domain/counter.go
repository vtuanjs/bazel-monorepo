package domain

import (
	"fmt"
	"time"
)

// Counter tracks a sequential code counter per (org, name) pair.
// current_val resets to 1 on a new calendar date.
type Counter struct {
	OrgID      string
	Name       string
	LastDate   time.Time
	CurrentVal int
	UpdatedAt  time.Time
}

// Code formats the counter as a sequential document code:
// <name>/<YYYYMMDD>/<05d>, e.g. "PO/20260626/00001".
func (c Counter) Code() string {
	return fmt.Sprintf("%s/%s/%05d", c.Name, c.LastDate.Format("20060102"), c.CurrentVal)
}
