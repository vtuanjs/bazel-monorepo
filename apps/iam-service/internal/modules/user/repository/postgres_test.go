package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	mock_user_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// stubTx satisfies database.DBTX (= pgx.Tx) so transaction.WithTx finds a tx in
// the context and runs the callback inline (no real Begin on a nil pool). Its
// embedded interface is never invoked because the querier is mocked.
type stubTx struct{ database.DBTX }

func TestUserRepo_GetUserByID(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *userRepo
		mockQ *mock_user_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_user_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &userRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetUserByID(ctx, gomock.Any(), userdb.GetUserByIDParams{ID: "user-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetUserByID(ctx, "user-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetUserByID(ctx, gomock.Any(), userdb.GetUserByIDParams{ID: "user-1"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetUserByID(ctx, "user-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &userdb.GetUserByIDRow{
			ID:        "user-1",
			Email:     "test@example.com",
			Password:  "hashed",
			Name:      "Test User",
			CreatedAt: now,
		}
		s.mockQ.EXPECT().GetUserByID(ctx, gomock.Any(), userdb.GetUserByIDParams{ID: "user-1"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetUserByID(ctx, "user-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", out.ID)
		assert.Equal(t, "test@example.com", out.Email)
	})
}

func TestUserRepo_InsertUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *userRepo
		mockQ *mock_user_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_user_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &userRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().SaveUser(ctx, gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.InsertUser(ctx, &domain.User{ID: "user-1", Email: "test@example.com", Name: "Test"})
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return duplicate error on unique violation", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().SaveUser(ctx, gomock.Any(), gomock.Any()).
			Return(nil, &pgconn.PgError{Code: "23505"})
		// act
		out, err := s.sut.InsertUser(ctx, &domain.User{ID: "user-1", Email: "test@example.com", Name: "Test"})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsDuplicateError(err))
	})

	t.Run("return user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &userdb.SaveUserRow{ID: "user-1", Email: "test@example.com", Name: "Test", CreatedAt: now}
		s.mockQ.EXPECT().SaveUser(ctx, gomock.Any(), gomock.Any()).Return(row, nil)
		// act
		out, err := s.sut.InsertUser(ctx, &domain.User{ID: "user-1", Email: "test@example.com", Name: "Test"})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", out.ID)
		assert.Equal(t, "test@example.com", out.Email)
	})
}

func TestUserRepo_RetryUpdateUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	// Carry a stub tx so transaction.WithTx runs the callback inline (db is nil).
	tctx := transaction.SetTx(ctx, stubTx{})

	type testSuite struct {
		sut   *userRepo
		mockQ *mock_user_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_user_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &userRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return not found when user is missing", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetUserByID(gomock.Any(), gomock.Any(), userdb.GetUserByIDParams{ID: "user-1"}).
			Return(nil, nil)
		// act
		out, err := s.sut.RetryUpdateUser(tctx, "user-1", func(*domain.User) error { return nil })
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when mutateFn fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetUserByID(gomock.Any(), gomock.Any(), userdb.GetUserByIDParams{ID: "user-1"}).
			Return(&userdb.GetUserByIDRow{ID: "user-1"}, nil)
		// act
		out, err := s.sut.RetryUpdateUser(tctx, "user-1", func(*domain.User) error { return errors.New("rule failed") })
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return conflict when update matches no rows", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetUserByID(gomock.Any(), gomock.Any(), userdb.GetUserByIDParams{ID: "user-1"}).
			Return(&userdb.GetUserByIDRow{ID: "user-1"}, nil)
		s.mockQ.EXPECT().UpdateUser(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, database.ErrNoRows)
		// act
		out, err := s.sut.RetryUpdateUser(tctx, "user-1", func(*domain.User) error { return nil })
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsConflictError(err))
	})

	t.Run("return duplicate error on unique violation", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetUserByID(gomock.Any(), gomock.Any(), userdb.GetUserByIDParams{ID: "user-1"}).
			Return(&userdb.GetUserByIDRow{ID: "user-1"}, nil)
		s.mockQ.EXPECT().UpdateUser(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, &pgconn.PgError{Code: "23505"})
		// act
		out, err := s.sut.RetryUpdateUser(tctx, "user-1", func(*domain.User) error { return nil })
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsDuplicateError(err))
	})

	t.Run("return updated user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetUserByID(gomock.Any(), gomock.Any(), userdb.GetUserByIDParams{ID: "user-1"}).
			Return(&userdb.GetUserByIDRow{ID: "user-1", Email: "test@example.com"}, nil)
		s.mockQ.EXPECT().UpdateUser(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&userdb.UpdateUserRow{ID: "user-1", Email: "test@example.com", Locked: true, Version: 1}, nil)
		// act
		out, err := s.sut.RetryUpdateUser(tctx, "user-1", func(u *domain.User) error {
			u.Locked = true
			return nil
		})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", out.ID)
		assert.True(t, out.Locked)
		assert.Equal(t, int32(1), out.Version)
	})
}

func TestUserRepo_FindByEmail(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *userRepo
		mockQ *mock_user_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_user_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &userRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetUserByEmail(ctx, gomock.Any(), userdb.GetUserByEmailParams{Email: "test@example.com"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.FindByEmail(ctx, "test@example.com")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetUserByEmail(ctx, gomock.Any(), userdb.GetUserByEmailParams{Email: "test@example.com"}).
			Return(nil, nil)
		// act
		out, err := s.sut.FindByEmail(ctx, "test@example.com")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &userdb.GetUserByEmailRow{ID: "user-1", Email: "test@example.com", Name: "Test", CreatedAt: now}
		s.mockQ.EXPECT().GetUserByEmail(ctx, gomock.Any(), userdb.GetUserByEmailParams{Email: "test@example.com"}).
			Return(row, nil)
		// act
		out, err := s.sut.FindByEmail(ctx, "test@example.com")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", out.ID)
		assert.Equal(t, "test@example.com", out.Email)
	})
}

func TestUserRepo_SaveCode(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *userRepo
		mockQ *mock_user_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_user_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &userRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().InsertUserCode(ctx, gomock.Any(), gomock.Any()).Return(errors.New("db error"))
		// act
		err := s.sut.SaveCode(ctx, &domain.UserCode{UserID: "user-1", Code: "123456", Kind: "EMAIL_VERIFY", ExpiresAt: time.Now()})
		// assert
		assert.Error(t, err)
	})

	t.Run("return nil on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().InsertUserCode(ctx, gomock.Any(), gomock.Any()).Return(nil)
		// act
		err := s.sut.SaveCode(ctx, &domain.UserCode{UserID: "user-1", Code: "123456", Kind: "EMAIL_VERIFY", ExpiresAt: time.Now()})
		// assert
		assert.NoError(t, err)
	})
}

func TestUserRepo_FindCode(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *userRepo
		mockQ *mock_user_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_user_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &userRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().FindUserCode(ctx, gomock.Any(), userdb.FindUserCodeParams{Code: "123456", Kind: "EMAIL_VERIFY"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.FindCode(ctx, "123456", "EMAIL_VERIFY")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().FindUserCode(ctx, gomock.Any(), userdb.FindUserCodeParams{Code: "123456", Kind: "EMAIL_VERIFY"}).
			Return(nil, nil)
		// act
		out, err := s.sut.FindCode(ctx, "123456", "EMAIL_VERIFY")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return user code on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		row := &userdb.UserCode{ID: "code-1", UserID: "user-1", Code: "123456", Kind: "EMAIL_VERIFY", ExpiresAt: now, CreatedAt: now}
		s.mockQ.EXPECT().FindUserCode(ctx, gomock.Any(), userdb.FindUserCodeParams{Code: "123456", Kind: "EMAIL_VERIFY"}).
			Return(row, nil)
		// act
		out, err := s.sut.FindCode(ctx, "123456", "EMAIL_VERIFY")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "code-1", out.ID)
		assert.Equal(t, "123456", out.Code)
	})
}

func TestUserRepo_MarkCodeUsed(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *userRepo
		mockQ *mock_user_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		q := mock_user_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &userRepo{db: nil, q: q}, mockQ: q}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().MarkUserCodeUsed(ctx, gomock.Any(), userdb.MarkUserCodeUsedParams{ID: "code-1"}).
			Return(errors.New("db error"))
		// act
		err := s.sut.MarkCodeUsed(ctx, "code-1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return nil on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().MarkUserCodeUsed(ctx, gomock.Any(), userdb.MarkUserCodeUsedParams{ID: "code-1"}).
			Return(nil)
		// act
		err := s.sut.MarkCodeUsed(ctx, "code-1")
		// assert
		assert.NoError(t, err)
	})
}
