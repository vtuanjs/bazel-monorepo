package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

// mutateReturn invokes the captured mutateFn against the given user and returns
// the mutated user, mirroring RetryUpdateUser's success path.
func mutateReturn(u *domain.User) func(context.Context, string, func(*domain.User) error) (*domain.User, error) {
	return func(_ context.Context, _ string, mutate func(*domain.User) error) (*domain.User, error) {
		if err := mutate(u); err != nil {
			return nil, err
		}
		return u, nil
	}
}
