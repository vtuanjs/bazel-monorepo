package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	mock_metadata_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

func TestCommand_ResyncMetadata(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")
	// Carry a stub tx so ResyncMetadata's transaction.WithTx runs its callback
	// inline (the command's db pool is nil in unit tests).
	ctx = testutil.StubTxCtx(ctx)

	type testSuite struct {
		sut      *command
		mockRepo *mock_metadata_domain.MockMetadataRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_metadata_domain.NewMockMetadataRepository(ctrl)
		return &testSuite{sut: &command{repo: mockRepo}, mockRepo: mockRepo}
	}

	t.Run("seed the whole catalog and count the inserted rows", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().InsertSystemMetadata(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, m *domain.Metadata) (bool, error) {
				assert.True(t, m.System)
				assert.Equal(t, "org-1", m.OrgID)
				assert.NotEmpty(t, m.ID)
				return true, nil
			}).Times(len(systemCatalog))
		// act
		created, err := s.sut.ResyncMetadata(ctx, domain.ResyncMetadataInput{OrgID: "org-1"})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(len(systemCatalog)), created)
	})

	t.Run("count only rows that were actually inserted", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — every entry already exists, so nothing is inserted
		s.mockRepo.EXPECT().InsertSystemMetadata(gomock.Any(), gomock.Any()).
			Return(false, nil).Times(len(systemCatalog))
		// act
		created, err := s.sut.ResyncMetadata(ctx, domain.ResyncMetadataInput{OrgID: "org-1"})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, int32(0), created)
	})

	t.Run("return error when a seed insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().InsertSystemMetadata(gomock.Any(), gomock.Any()).
			Return(false, errors.New("db down"))
		// act
		created, err := s.sut.ResyncMetadata(ctx, domain.ResyncMetadataInput{OrgID: "org-1"})
		// assert
		assert.Error(t, err)
		assert.Equal(t, int32(0), created)
	})
}

func TestSystemCatalog(t *testing.T) {
	t.Parallel()

	t.Run("cover every seeded reference type", func(t *testing.T) {
		byType := map[domain.Type]int{}
		for _, e := range systemCatalog {
			byType[e.Type]++
		}
		// The legacy generateData task seeded exactly these four catalogs.
		assert.Equal(t, 28, byType[domain.TypeProductType])
		assert.Equal(t, 58, byType[domain.TypeProductUOM])
		assert.Equal(t, 5, byType[domain.TypeWarehouseType])
		assert.Equal(t, 1, byType[domain.TypeComboUOM])
	})

	t.Run("carry a display name in both languages", func(t *testing.T) {
		for _, e := range systemCatalog {
			assert.NotEmpty(t, e.Vi, "vi missing for %s/%s", e.Type, e.En)
			assert.NotEmpty(t, e.En, "en missing for %s", e.Type)
		}
	})
}
