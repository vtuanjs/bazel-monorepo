package domain

import "github.com/vtuanjsorg/monorepo/libs/go/errs"

var (
	ErrConfigKeyNotFound = errs.NewNotFoundError("CONFIG_KEY_NOT_FOUND", "config key not found", nil)
	ErrOrgConfigNotFound = errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
)
