package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/outboxevent"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

func (c *command) RegisterUser(ctx context.Context, in domain.CreateInput) (*domain.UserOutput, error) {
	hashed, err := sharedcrypto.Hash(in.Password)
	if err != nil {
		return nil, err
	}
	u := domain.New(in.Email, hashed, in.Name, in.FirstName, in.LastName)
	u.Salutation = in.Salutation
	u.Role = domain.RoleUser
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

		// Emit the UserRegisteredEvent through the transactional outbox: the
		// event row commits atomically with the user insert, so the event is
		// never lost or dual-written. A relay (Debezium) ships it to Kafka.
		// AggregateType doubles as the Kafka topic (Debezium routes by it).
		aggID := saved.ID
		return c.outbox.Insert(txCtx, transaction.TxFromCtx(txCtx), outboxevent.OutboxEventInsert{
			AggregateID:   &aggID, // partition key = user id → per-user ordering
			AggregateType: domain.TopicUserRegistered,
			EventType:     "UserRegistered",
			Payload: domain.UserRegisteredEvent{
				UserID:       saved.ID,
				Email:        saved.Email,
				Name:         saved.Name,
				RegisteredAt: time.Now().UTC(),
			},
		})
	}); err != nil {
		return nil, err
	}

	return domain.ToOutput(saved), nil
}
