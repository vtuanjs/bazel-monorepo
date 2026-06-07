package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
)

func (c *Command) RegisterUser(ctx context.Context, in domain.CreateInput) (*domain.UserOutput, error) {
	exists, err := c.Users.ExistsByEmail(ctx, in.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrEmailAlreadyExists
	}
	hashed, err := sharedcrypto.Hash(in.Password)
	if err != nil {
		return nil, err
	}
	u := domain.New(in.Email, hashed, in.Name, in.FirstName, in.LastName)
	u.Salutation = in.Salutation
	if err := c.Users.Save(ctx, u); err != nil {
		return nil, err
	}

	// Generate email verification code
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	code := base64.URLEncoding.EncodeToString(b)
	expiresAt := time.Now().UTC().Add(24 * time.Hour)
	_ = c.Users.SaveCode(ctx, &domain.UserCode{
		UserID:    u.ID,
		Code:      code,
		Kind:      domain.CodeKindEmailVerification,
		ExpiresAt: expiresAt,
	})

	return domain.ToOutput(u), nil
}
