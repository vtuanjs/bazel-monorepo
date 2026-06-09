package db

// DB returns the underlying database connection used by Queries.
func (q *Queries) DB() DBTX {
	return q.db
}
