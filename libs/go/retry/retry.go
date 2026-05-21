// Package retry provides simple retry with exponential backoff.
package retry

import (
	"time"
)

// Do calls fn up to maxAttempts times, waiting baseDelay * 2^attempt between retries.
// It returns the last error if all attempts fail.
func Do(maxAttempts int, baseDelay time.Duration, fn func() error) error {
	var err error
	for i := 0; i < maxAttempts; i++ {
		if err = fn(); err == nil {
			return nil
		}
		if i < maxAttempts-1 {
			time.Sleep(baseDelay * (1 << i))
		}
	}
	return err
}
