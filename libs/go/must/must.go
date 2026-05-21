// Package must provides helpers that panic on error, for use in init code.
package must

// Must panics if err is non-nil, otherwise returns v.
func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// OK panics if err is non-nil.
func OK(err error) {
	if err != nil {
		panic(err)
	}
}
