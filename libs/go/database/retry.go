package database

import (
	"context"
	"fmt"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

const (
	retryMaxAttempts = 3
	retryBaseDelay   = 10 * time.Millisecond
)

// WithRetry calls fn up to 3 times (exponential backoff from 10ms) while it
// fails with errs.CodeConcurrentUpdateError; any other error, or success,
// returns immediately. It opens no transaction: use it for an optimistic-lock
// read-modify-write whose write is a single version-guarded UPDATE (atomic on
// its own). Each attempt must re-read so it sees the latest version.
//
// Safe inside a caller's transaction too: under READ COMMITTED a version
// mismatch does not abort the tx, and the re-read sees the newly committed row.
func WithRetry(ctx context.Context, fn func() error) error {
	var err error
	for attempt := 0; attempt < retryMaxAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(retryBaseDelay * (1 << (attempt - 1))):
			}
		}
		if err = fn(); err == nil || !errs.IsConcurrentUpdateError(err) {
			return err
		}
	}
	return fmt.Errorf("failed after %d attempts: %w", retryMaxAttempts, err)
}
