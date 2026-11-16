package usecase

import "context"

// NextCode mints the next sequential code for (orgID, name).
// Format: <name>/<YYYYMMDD>/<05d>  e.g. "PO/20260626/00001"
// Callers can wrap this inside transaction.WithTx if they need atomicity.
func (c *Command) NextCode(ctx context.Context, orgID, name string) (string, error) {
	counter, err := c.repo.NextCounter(ctx, c.getDB(ctx), orgID, name)
	if err != nil {
		return "", err
	}
	return counter.Code(), nil
}

// NextCount mints the next raw sequence value for (orgID, name), without the
// date/prefix formatting NextCode applies. Used for numeric display numbers
// such as metadata.no.
// Callers can wrap this inside transaction.WithTx if they need atomicity.
func (c *Command) NextCount(ctx context.Context, orgID, name string) (int32, error) {
	counter, err := c.repo.NextCounter(ctx, c.getDB(ctx), orgID, name)
	if err != nil {
		return 0, err
	}
	return int32(counter.CurrentVal), nil
}
