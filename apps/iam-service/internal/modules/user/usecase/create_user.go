package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

func (c *command) RegisterUser(ctx context.Context, in domain.CreateInput) (*domain.UserOutput, error) {
	hashed, err := sharedcrypto.Hash(in.Password)
	if err != nil {
		return nil, err
	}
	u := domain.New(in.Email, hashed, in.Name, in.FirstName, in.LastName)
	u.Salutation = in.Salutation
	// Self-registration: there is no authenticated actor, so created_by_id /
	// updated_by_id stay empty (persisted as NULL).

	var saved *domain.User
	if err = transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		var err error
		saved, err = c.users.InsertUser(txCtx, &u)
		if err != nil {
			return err
		}

		b := make([]byte, 32)
		_, _ = rand.Read(b)
		code := base64.URLEncoding.EncodeToString(b)
		expiresAt := time.Now().UTC().Add(24 * time.Hour)
		_ = c.users.SaveCode(txCtx, &domain.UserCode{
			UserID:    saved.ID,
			Code:      code,
			Kind:      domain.CodeKindEmailVerification,
			ExpiresAt: expiresAt,
		})
		return nil
	}); err != nil {
		return nil, err
	}

	c.publishRegistered(ctx, saved)

	return domain.ToOutput(saved), nil
}

// publishRegistered emits a UserRegisteredEvent best-effort: registration has
// already committed, so a publish failure is logged but never fails the call.
// A nil publisher (e.g. Kafka not configured, or unit tests) is a no-op.
func (c *command) publishRegistered(ctx context.Context, u *domain.User) {
	if c.publisher == nil {
		return
	}
	payload, err := json.Marshal(domain.UserRegisteredEvent{
		UserID:       u.ID,
		Email:        u.Email,
		Name:         u.Name,
		RegisteredAt: time.Now().UTC(),
	})
	if err != nil {
		slog.Error("user: marshal registered event", "user_id", u.ID, "err", err)
		return
	}
	if err := c.publisher.Publish(ctx, kafka.Message{
		Topic: domain.TopicUserRegistered,
		Key:   []byte(u.ID),
		Value: payload,
	}); err != nil {
		slog.Error("user: publish registered event", "user_id", u.ID, "err", err)
	}
}
