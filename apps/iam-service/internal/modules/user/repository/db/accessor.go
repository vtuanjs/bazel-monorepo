package db

// DB returns the underlying database connection used by Queries.
// Used by repositories that need raw SQL access (e.g. for tables not in the Querier interface).
func (q *Queries) DB() DBTX {
	return q.db
}
