package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/constants"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/outbox"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

func (c *Command) RegisterUser(ctx context.Context, in domain.CreateInput) (*domain.UserOutput, error) {
	hashed, err := sharedcrypto.Hash(in.Password)
	if err != nil {
		return nil, err
	}
	u := domain.Register(in, hashed)

	var saved *domain.User
	if err = transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		var err error
		saved, err = c.users.InsertUser(txCtx, &u)
		if err != nil {
			return err
		}

		uc := domain.NewEmailVerificationCode(saved.ID, time.Now().UTC())
		_ = c.users.SaveCode(txCtx, &uc)

		// Emit the UserRegisteredEvent through the transactional outbox: the
		// event row commits atomically with the user insert, so the event is
		// never lost or dual-written. A relay (Debezium) ships it to Kafka.
		// AggregateType doubles as the Kafka topic (Debezium routes by it).
		aggID := saved.ID
		return c.outbox.Insert(txCtx, transaction.TxFromCtx(txCtx), outbox.InsertInput{
			AggregateID:   &aggID, // partition key = user id → per-user ordering
			AggregateType: constants.TopicUserRegistered,
			EventType:     domain.UserRegisteredType,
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

func (c *Command) VerifyEmail(ctx context.Context, code string) (*domain.UserOutput, error) {
	uc, err := c.findUsableCode(ctx, code, domain.CodeKindEmailVerification)
	if err != nil {
		return nil, err
	}
	var saved *domain.User
	err = transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		if err := c.users.MarkCodeUsed(txCtx, uc.ID); err != nil {
			return err
		}
		saved, err = c.users.RetryUpdateUser(txCtx, uc.UserID, func(u *domain.User) error {
			if err := u.VerifyEmail(); err != nil {
				return err
			}
			// Unauthenticated: the user proved ownership via the verification code.
			u.MarkUpdated(u.ID)
			return nil
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}

func (c *Command) ResendVerification(ctx context.Context, username string) error {
	u, err := c.users.FindByEmail(ctx, username)
	if err != nil {
		return nil
	}
	if u.Activated {
		return nil
	}
	uc := domain.NewEmailVerificationCode(u.ID, time.Now().UTC())
	_ = c.users.SaveCode(ctx, &uc)
	return nil
}
