package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) CreateChecking(ctx context.Context, in domain.CreateCheckingInput) (*domain.CheckingOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	code, err := c.counter.NextCode(ctx, in.OrgID, "CHK")
	if err != nil {
		return nil, err
	}

	ch := domain.Create(in, code, actorID)

	saved, err := c.repo.InsertChecking(ctx, &ch)
	if err != nil {
		return nil, err
	}

	out := domain.ToOutput(saved)
	if len(in.Attachments) > 0 {
		attachments, err := c.attach.ReplaceAttachments(ctx, in.OrgID, saved.ID, "CHECKING", in.Attachments)
		if err != nil {
			return nil, err
		}
		out.Attachments = attachments
	}
	return out, nil
}

// RegisterDriver creates a new checking record from a public (unauthenticated) driver self-registration.
// orgID comes from the request body since there is no auth context.
func (c *Command) RegisterDriver(ctx context.Context, in domain.RegisterDriverInput) (*domain.CheckingOutput, error) {
	code, err := c.counter.NextCode(ctx, in.OrgID, "CHK")
	if err != nil {
		return nil, err
	}

	ch := domain.RegisterDriver(in, code)

	saved, err := c.repo.InsertChecking(ctx, &ch)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}

func (c *Command) UpdateChecking(ctx context.Context, in domain.UpdateCheckingInput) (*domain.CheckingOutput, error) {
	result, err := c.repo.RetryUpdateChecking(ctx, in.ID, in.OrgID, func(ch *domain.Checking) error {
		ch.Update(in)
		ch.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}

	out := domain.ToOutput(result)
	if len(in.Attachments) > 0 {
		attachments, err := c.attach.ReplaceAttachments(ctx, in.OrgID, result.ID, "CHECKING", in.Attachments)
		if err != nil {
			return nil, err
		}
		out.Attachments = attachments
	}
	return out, nil
}

func (c *Command) DeleteChecking(ctx context.Context, in domain.DeleteCheckingInput) error {
	_, err := c.repo.RetryUpdateChecking(ctx, in.ID, in.OrgID, func(ch *domain.Checking) error {
		ch.SoftDelete()
		ch.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}
