// Package iamsdk is a read-only client for the IAM service's feature flags and
// org configs.
//
// It authenticates with a shared secret key, polls IAM on an interval, caches
// the results in memory, and answers reads locally — there is no per-call
// network round-trip. It is intended for backend services that need to read
// flags/configs frequently and cheaply.
//
// Usage:
//
//	c, err := iamsdk.New(iamsdk.Options{
//	    BaseURL:   "http://iam-service:8083",
//	    SecretKey: os.Getenv("IAM_SECRET_READ"),
//	})
//	if err != nil {
//	    return err
//	}
//	if err := c.Start(ctx); err != nil { // synchronous initial load, then background polling
//	    return err
//	}
//	defer c.Close()
//
//	if c.IsEnabled("checkout_v2", orgID) {
//	    // ...
//	}
//	if v, ok := c.GetConfig(orgID, "THEME"); ok {
//	    // ...
//	}
package iamsdk
