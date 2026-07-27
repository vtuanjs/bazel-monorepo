package usecase

import "context"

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
