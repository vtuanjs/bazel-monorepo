package transport

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	mock_oc_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain/mock"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

func strPtr(s string) *string { return &s }

func TestOrgConfigHandler_SetOrgConfig(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_oc_domain.MockOrgConfigCommandPort
		mockQry *mock_oc_domain.MockOrgConfigQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_oc_domain.NewMockOrgConfigCommandPort(ctrl)
		qry := mock_oc_domain.NewMockOrgConfigQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().SetOrgConfig(ctx, domain.SetOrgConfigInput{OrgID: "org-1", KeyID: "key-1", Value: "dark"}).
			Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.SetOrgConfig(ctx, connect.NewRequest(&iamv1.SetOrgConfigRequest{OrgId: "org-1", KeyId: "key-1", Value: "dark"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return config on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		out := &domain.OrgConfig{ID: "cfg-1", OrgID: "org-1", KeyID: "key-1", Value: "dark", CreatedAt: now}
		s.mockCmd.EXPECT().SetOrgConfig(ctx, domain.SetOrgConfigInput{OrgID: "org-1", KeyID: "key-1", Value: "dark"}).
			Return(out, nil)
		// act
		resp, err := s.sut.SetOrgConfig(ctx, connect.NewRequest(&iamv1.SetOrgConfigRequest{OrgId: "org-1", KeyId: "key-1", Value: "dark"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "cfg-1", resp.Msg.Config.Id)
		assert.Equal(t, "key-1", resp.Msg.Config.KeyId)
		assert.Equal(t, "dark", resp.Msg.Config.Value)
	})
}

func TestOrgConfigHandler_DeleteOrgConfig(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_oc_domain.MockOrgConfigCommandPort
		mockQry *mock_oc_domain.MockOrgConfigQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_oc_domain.NewMockOrgConfigCommandPort(ctrl)
		qry := mock_oc_domain.NewMockOrgConfigQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().DeleteOrgConfig(ctx, "org-1", "THEME").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.DeleteOrgConfig(ctx, connect.NewRequest(&iamv1.DeleteOrgConfigRequest{OrgId: "org-1", KeyId: "THEME"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return config on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		out := &domain.OrgConfig{ID: "cfg-1", OrgID: "org-1", KeyID: "key-1", Value: "dark", CreatedAt: now}
		s.mockCmd.EXPECT().DeleteOrgConfig(ctx, "org-1", "THEME").Return(out, nil)
		// act
		resp, err := s.sut.DeleteOrgConfig(ctx, connect.NewRequest(&iamv1.DeleteOrgConfigRequest{OrgId: "org-1", KeyId: "THEME"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "cfg-1", resp.Msg.Config.Id)
	})
}

func TestOrgConfigHandler_GetOrgConfig(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_oc_domain.MockOrgConfigCommandPort
		mockQry *mock_oc_domain.MockOrgConfigQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_oc_domain.NewMockOrgConfigCommandPort(ctrl)
		qry := mock_oc_domain.NewMockOrgConfigQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().GetOrgConfig(ctx, "org-1", "THEME").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.GetOrgConfig(ctx, connect.NewRequest(&iamv1.GetOrgConfigRequest{OrgId: "org-1", KeyId: "THEME"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return config on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		out := &domain.OrgConfig{ID: "cfg-1", OrgID: "org-1", KeyID: "key-1", Value: "dark", CreatedAt: now}
		s.mockQry.EXPECT().GetOrgConfig(ctx, "org-1", "key-1").Return(out, nil)
		// act
		resp, err := s.sut.GetOrgConfig(ctx, connect.NewRequest(&iamv1.GetOrgConfigRequest{OrgId: "org-1", KeyId: "key-1"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "cfg-1", resp.Msg.Config.Id)
		assert.Equal(t, "key-1", resp.Msg.Config.KeyId)
		assert.Equal(t, "dark", resp.Msg.Config.Value)
	})
}

func TestOrgConfigHandler_ListOrgConfigs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_oc_domain.MockOrgConfigCommandPort
		mockQry *mock_oc_domain.MockOrgConfigQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_oc_domain.NewMockOrgConfigCommandPort(ctrl)
		qry := mock_oc_domain.NewMockOrgConfigQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().ListOrgConfigs(ctx, gomock.Any()).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.ListOrgConfigs(ctx, connect.NewRequest(&iamv1.ListOrgConfigsRequest{OrgId: strPtr("org-1")}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return configs on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		result := &domain.ListOrgConfigsResult{
			Items: []domain.OrgConfig{
				{ID: "cfg-1", OrgID: "org-1", KeyID: "key-1", Value: "dark", CreatedAt: now},
				{ID: "cfg-2", OrgID: "org-1", KeyID: "key-2", Value: "en", CreatedAt: now},
			},
			Total: 2,
		}
		s.mockQry.EXPECT().ListOrgConfigs(ctx, gomock.Any()).Return(result, nil)
		// act
		resp, err := s.sut.ListOrgConfigs(ctx, connect.NewRequest(&iamv1.ListOrgConfigsRequest{OrgId: strPtr("org-1")}))
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Configs, 2)
		assert.Equal(t, "cfg-1", resp.Msg.Configs[0].Id)
	})
}

func TestOrgConfigHandler_ListAllOrgConfigs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_oc_domain.MockOrgConfigCommandPort
		mockQry *mock_oc_domain.MockOrgConfigQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_oc_domain.NewMockOrgConfigCommandPort(ctrl)
		qry := mock_oc_domain.NewMockOrgConfigQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().ListAllOrgConfigs(ctx, gomock.Any()).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.ListAllOrgConfigs(ctx, connect.NewRequest(&iamv1.ListAllOrgConfigsRequest{}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return all configs on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		result := &domain.ListAllOrgConfigsResult{
			Items: []domain.OrgConfigEntry{
				{OrgID: "org-1", KeyName: "THEME", Value: "dark"},
				{OrgID: "org-2", KeyName: "LANG", Value: "en"},
			},
			Total: 2,
		}
		s.mockQry.EXPECT().ListAllOrgConfigs(ctx, gomock.Any()).Return(result, nil)
		// act
		resp, err := s.sut.ListAllOrgConfigs(ctx, connect.NewRequest(&iamv1.ListAllOrgConfigsRequest{}))
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Configs, 2)
		assert.Equal(t, "org-1", resp.Msg.Configs[0].OrgId)
		assert.Equal(t, "THEME", resp.Msg.Configs[0].KeyId)
		assert.Equal(t, "dark", resp.Msg.Configs[0].Value)
	})
}
