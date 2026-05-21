// Package chunk provides slice chunking utilities.
package chunk

// Of splits slice s into sub-slices of at most size n.
func Of[T any](s []T, n int) [][]T {
	if n <= 0 {
		return nil
	}
	var chunks [][]T
	for len(s) > 0 {
		if len(s) < n {
			n = len(s)
		}
		chunks = append(chunks, s[:n])
		s = s[n:]
	}
	return chunks
}
