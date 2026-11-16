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
	mockdatabase "github.com/vtuanjsorg/monorepo/libs/go/database/mock"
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

	t.Run("return concurrent update error when every attempt matches no rows", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetUserByID(gomock.Any(), gomock.Any(), userdb.GetUserByIDParams{ID: "user-1"}).
			Return(&userdb.GetUserByIDRow{ID: "user-1"}, nil).Times(3)
		s.mockQ.EXPECT().UpdateUser(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, database.ErrNoRows).Times(3)
		// act — re-read + retry until attempts run out
		out, err := s.sut.RetryUpdateUser(tctx, "user-1", func(*domain.User) error { return nil })
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsConcurrentUpdateError(err))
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

	t.Run("read and write on the pool without opening a tx when ctx carries no tx", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_user_repo.NewMockQuerier(ctrl)
		mockPool := mockdatabase.NewMockPool(ctrl) // no Begin expected
		sut := &userRepo{db: mockPool, q: mockQ}
		// arrange
		mockQ.EXPECT().GetUserByID(ctx, mockPool, userdb.GetUserByIDParams{ID: "user-1"}).
			Return(&userdb.GetUserByIDRow{ID: "user-1", Version: 1}, nil)
		mockQ.EXPECT().UpdateUser(ctx, mockPool, gomock.Any()).
			Return(&userdb.UpdateUserRow{ID: "user-1", Version: 2}, nil)
		// act
		out, err := sut.RetryUpdateUser(ctx, "user-1", func(*domain.User) error { return nil })
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(2), out.Version)
	})

	t.Run("reload and retry when another writer bumped the version", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_user_repo.NewMockQuerier(ctrl)
		mockPool := mockdatabase.NewMockPool(ctrl)
		sut := &userRepo{db: mockPool, q: mockQ}
		// arrange
		gomock.InOrder(
			mockQ.EXPECT().GetUserByID(ctx, mockPool, gomock.Any()).
				Return(&userdb.GetUserByIDRow{ID: "user-1", Version: 1}, nil),
			mockQ.EXPECT().UpdateUser(ctx, mockPool, gomock.Any()).Return(nil, database.ErrNoRows),
			mockQ.EXPECT().GetUserByID(ctx, mockPool, gomock.Any()).
				Return(&userdb.GetUserByIDRow{ID: "user-1", Version: 2}, nil),
			mockQ.EXPECT().UpdateUser(ctx, mockPool, gomock.Any()).
				DoAndReturn(func(_ context.Context, _ userdb.DBTX, arg userdb.UpdateUserParams) (*userdb.UpdateUserRow, error) {
					assert.Equal(t, int32(2), arg.Version)
					return &userdb.UpdateUserRow{ID: "user-1", Version: 3}, nil
				}),
		)
		// act
		out, err := sut.RetryUpdateUser(ctx, "user-1", func(*domain.User) error { return nil })
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(3), out.Version)
	})

	t.Run("read and write on the caller's tx when ctx carries one", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_user_repo.NewMockQuerier(ctrl)
		mockPool := mockdatabase.NewMockPool(ctrl)
		mockTx := mockdatabase.NewMockDBTX(ctrl)
		sut := &userRepo{db: mockPool, q: mockQ}
		txCtx := transaction.SetTx(ctx, database.DBTX(mockTx))
		// arrange — both statements must use the caller's tx, never the pool
		mockQ.EXPECT().GetUserByID(txCtx, mockTx, gomock.Any()).
			Return(&userdb.GetUserByIDRow{ID: "user-1", Version: 1}, nil)
		mockQ.EXPECT().UpdateUser(txCtx, mockTx, gomock.Any()).
			Return(&userdb.UpdateUserRow{ID: "user-1", Version: 2}, nil)
		// act
		out, err := sut.RetryUpdateUser(txCtx, "user-1", func(*domain.User) error { return nil })
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(2), out.Version)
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

	t.Run("return nil when the code is consumed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().MarkUserCodeUsed(ctx, gomock.Any(), userdb.MarkUserCodeUsedParams{ID: "c1"}).Return(int64(1), nil)
		// act
		err := s.sut.MarkCodeUsed(ctx, "c1")
		// assert
		assert.NoError(t, err)
	})

	t.Run("return already used when no row matched", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — already used, expired, or a concurrent request won
		s.mockQ.EXPECT().MarkUserCodeUsed(ctx, gomock.Any(), userdb.MarkUserCodeUsedParams{ID: "c1"}).Return(int64(0), nil)
		// act
		err := s.sut.MarkCodeUsed(ctx, "c1")
		// assert
		assert.True(t, errs.IsKey(err, "USER_CODE_ALREADY_USED"))
	})

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().MarkUserCodeUsed(ctx, gomock.Any(), userdb.MarkUserCodeUsedParams{ID: "c1"}).Return(int64(0), errors.New("db error"))
		// act
		err := s.sut.MarkCodeUsed(ctx, "c1")
		// assert
		assert.EqualError(t, err, "db error")
	})
}

func TestToDBRolePtr(t *testing.T) {
	t.Parallel()

	t.Run("return nil when role is empty", func(t *testing.T) {
		assert.Nil(t, toDBRolePtr(""))
	})

	t.Run("return the db role when role is set", func(t *testing.T) {
		got := toDBRolePtr(domain.UserRole("USER"))
		assert.NotNil(t, got)
		assert.Equal(t, userdb.UserRoleUSER, *got)
	})
}

func TestUserRepo_RetryUpdateUser_NullRole(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	t.Run("write role as NULL when the stored role is NULL", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_user_repo.NewMockQuerier(ctrl)
		sut := &userRepo{db: nil, q: mockQ}
		// arrange — row with role NULL must not be written back as "" (invalid enum)
		mockQ.EXPECT().GetUserByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&userdb.GetUserByIDRow{ID: "user-1", Role: nil}, nil)
		mockQ.EXPECT().UpdateUser(gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, _ userdb.DBTX, arg userdb.UpdateUserParams) (*userdb.UpdateUserRow, error) {
				assert.Nil(t, arg.Role)
				return &userdb.UpdateUserRow{ID: "user-1", Version: 1}, nil
			})
		// act
		_, err := sut.RetryUpdateUser(ctx, "user-1", func(u *domain.User) error { u.Locked = true; return nil })
		// assert
		assert.NoError(t, err)
	})
}
