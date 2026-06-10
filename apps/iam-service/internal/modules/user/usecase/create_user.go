package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
)

func (c *command) RegisterUser(ctx context.Context, in domain.CreateInput) (*domain.UserOutput, error) {
	hashed, err := sharedcrypto.Hash(in.Password)
	if err != nil {
		return nil, err
	}
	u := domain.New(in.Email, hashed, in.Name, in.FirstName, in.LastName)
	u.Salutation = in.Salutation
	saved, err := c.users.SaveUser(ctx, &u)
	if err != nil {
		return nil, err
	}

	b := make([]byte, 32)
	_, _ = rand.Read(b)
	code := base64.URLEncoding.EncodeToString(b)
	expiresAt := time.Now().UTC().Add(24 * time.Hour)
	_ = c.users.SaveCode(ctx, &domain.UserCode{
		UserID:    saved.ID,
		Code:      code,
		Kind:      domain.CodeKindEmailVerification,
		ExpiresAt: expiresAt,
	})

	return domain.ToOutput(saved), nil
}
