package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	attachmentsdomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	mock_attach "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain/mock"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/domain"
	partnerdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/repository/db"
	mock_partner_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_GetPartner(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut        *Query
		mockQ      *mock_partner_repo.MockQuerier
		mockAttach *mock_attach.MockAttachmentRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockQ := mock_partner_repo.NewMockQuerier(ctrl)
		mockAttach := mock_attach.NewMockAttachmentRepository(ctrl)
		return &testSuite{
			sut:        NewQuery(nil, mockQ, mockAttach),
			mockQ:      mockQ,
			mockAttach: mockAttach,
		}
	}

	t.Run("return not found when no row matches", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetPartnerByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.GetPartner(ctx, "missing", "org-1")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
		assert.Nil(t, out)
	})

	t.Run("return error when listing attachments fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetPartnerByID(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&partnerdb.Partner{ID: "p-1", OrgID: "org-1"}, nil)
		s.mockAttach.EXPECT().ListAttachments(gomock.Any(), gomock.Any(), "org-1", "p-1", "PARTNER").
			Return(nil, errors.New("db down"))
		// act
		out, err := s.sut.GetPartner(ctx, "p-1", "org-1")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("map the row and attach its attachments", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetPartnerByID(gomock.Any(), gomock.Any(), partnerdb.GetPartnerByIDParams{
			ID: "p-1", OrgID: "org-1",
		}).Return(&partnerdb.Partner{
			ID:          "p-1",
			OrgID:       "org-1",
			Name:        "Acme",
			Code:        "PTN/1",
			PartnerType: partnerdb.PartnerType(domain.PartnerTypeCustomer),
		}, nil)
		s.mockAttach.EXPECT().ListAttachments(gomock.Any(), gomock.Any(), "org-1", "p-1", "PARTNER").
			Return([]attachmentsdomain.Attachment{{ID: "a-1", URL: "https://x/1"}}, nil)
		// act
		out, err := s.sut.GetPartner(ctx, "p-1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "Acme", out.Name)
		assert.Equal(t, domain.PartnerTypeCustomer, out.PartnerType)
		assert.Len(t, out.Attachments, 1)
		assert.Equal(t, "https://x/1", out.Attachments[0].URL)
	})
}
