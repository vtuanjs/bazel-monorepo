package domain

import "github.com/vtuanjsorg/monorepo/libs/go/errs"

var ErrFeatureFlagNotFound = errs.NewNotFoundError("FEATURE_FLAG_NOT_FOUND", "feature flag not found", nil)
