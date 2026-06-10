package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	tokendb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/repository/db"
	mock_token_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestTokenRepo_SaveToken(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *tokenRepo
		mockQ *mock_token_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_token_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &tokenRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().UpsertToken(ctx, gomock.Any(), gomock.Any()).Return(errors.New("db error"))
		// arrange
		tok := &domain.Token{ID: "tok-1", UserID: "u-1", JTI: "jti-1", Kind: domain.KindAccess, ExpiresAt: time.Now()}
		// act
		err := s.sut.SaveToken(ctx, tok)
		// assert
		assert.Error(t, err)
	})

	t.Run("return nil on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().UpsertToken(ctx, gomock.Any(), gomock.Any()).Return(nil)
		// arrange
		tok := &domain.Token{ID: "tok-1", UserID: "u-1", JTI: "jti-1", Kind: domain.KindAccess, ExpiresAt: time.Now()}
		// act
		err := s.sut.SaveToken(ctx, tok)
		// assert
		assert.NoError(t, err)
	})
}

func TestTokenRepo_GetTokenByJTI(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *tokenRepo
		mockQ *mock_token_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_token_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &tokenRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetTokenByJTI(ctx, gomock.Any(), tokendb.GetTokenByJTIParams{Jti: "jti-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetTokenByJTI(ctx, "jti-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetTokenByJTI(ctx, gomock.Any(), tokendb.GetTokenByJTIParams{Jti: "jti-1"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetTokenByJTI(ctx, "jti-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return token on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &tokendb.GetTokenByJTIRow{
			ID:        "tok-1",
			UserID:    "u-1",
			Jti:       "jti-1",
			Kind:      "ACCESS",
			ExpiresAt: now,
			CreatedAt: now,
		}
		s.mockQ.EXPECT().GetTokenByJTI(ctx, gomock.Any(), tokendb.GetTokenByJTIParams{Jti: "jti-1"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetTokenByJTI(ctx, "jti-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "tok-1", out.ID)
		assert.Equal(t, "jti-1", out.JTI)
		assert.Equal(t, domain.KindAccess, out.Kind)
	})
}

func TestTokenRepo_RevokeAllForUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *tokenRepo
		mockQ *mock_token_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_token_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &tokenRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().RevokeAllUserTokens(ctx, gomock.Any(), tokendb.RevokeAllUserTokensParams{UserID: "u-1"}).
			Return(errors.New("db error"))
		// act
		err := s.sut.RevokeAllForUser(ctx, "u-1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return nil on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().RevokeAllUserTokens(ctx, gomock.Any(), tokendb.RevokeAllUserTokensParams{UserID: "u-1"}).
			Return(nil)
		// act
		err := s.sut.RevokeAllForUser(ctx, "u-1")
		// assert
		assert.NoError(t, err)
	})
}

func TestTokenRepo_DeleteExpired(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *tokenRepo
		mockQ *mock_token_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_token_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &tokenRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().DeleteExpiredTokens(ctx, gomock.Any()).Return(errors.New("db error"))
		// act
		err := s.sut.DeleteExpired(ctx)
		// assert
		assert.Error(t, err)
	})

	t.Run("return nil on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().DeleteExpiredTokens(ctx, gomock.Any()).Return(nil)
		// act
		err := s.sut.DeleteExpired(ctx)
		// assert
		assert.NoError(t, err)
	})
}
