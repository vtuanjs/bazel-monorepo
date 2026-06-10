package iamsdk

import (
	"net/http"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// Logger is the minimal logging surface the SDK needs. *slog.Logger satisfies it.
type Logger interface {
	Error(msg string, args ...any)
}

// Options configures the SDK client.
type Options struct {
	// BaseURL of the IAM service, e.g. "http://iam-service:8083". Required.
	BaseURL string
	// SecretKey is the shared read key sent as the "secret-key" header. Required.
	SecretKey string
	// PollInterval between cache refreshes. Defaults to 30s.
	PollInterval time.Duration
	// PageSize is the page size used when listing flags/configs. Defaults to 200.
	PageSize int
	// HTTPClient used for transport. When nil, a client with a 15s timeout is used.
	HTTPClient *http.Client
	// Logger receives poll-failure messages. When nil, failures are silent.
	Logger Logger
}

const (
	defaultPollInterval = 30 * time.Second
	defaultPageSize     = 200
	defaultTimeout      = 15 * time.Second
)

func (o *Options) validate() error {
	if o.BaseURL == "" {
		return errs.NewValidationError("IAM_SDK_BASE_URL_REQUIRED", "BaseURL is required", nil)
	}
	if o.SecretKey == "" {
		return errs.NewValidationError("IAM_SDK_SECRET_KEY_REQUIRED", "SecretKey is required", nil)
	}
	return nil
}

func (o *Options) applyDefaults() {
	o.PollInterval = val.Or(o.PollInterval, defaultPollInterval)
	o.PageSize = val.Or(o.PageSize, defaultPageSize)
	if o.HTTPClient == nil {
		o.HTTPClient = &http.Client{Timeout: defaultTimeout}
	}
	if o.Logger == nil {
		o.Logger = noopLogger{}
	}
}

type noopLogger struct{}

func (noopLogger) Error(string, ...any) {}
