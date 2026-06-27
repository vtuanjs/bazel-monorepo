package usecase

import (
	"context"
	"fmt"
)

// NextCode mints the next sequential code for (orgID, name).
// Format: <name>/<YYYYMMDD>/<05d>  e.g. "PO/20260626/00001"
// Callers can wrap this inside transaction.WithTx if they need atomicity.
func (c *Command) NextCode(ctx context.Context, orgID, name string) (string, error) {
	counter, err := c.repo.NextCounter(ctx, c.getDB(ctx), orgID, name)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/%s/%05d", name, counter.LastDate.Format("20060102"), counter.CurrentVal), nil
}
