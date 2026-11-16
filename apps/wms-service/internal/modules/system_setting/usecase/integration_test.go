//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/domain"
	systemsettingrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository"
	systemsettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

const testOrgID = "org-system-setting-test"

type SystemSettingSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
}

func TestSystemSettingSuite(t *testing.T) {
	suite.Run(t, new(SystemSettingSuite))
}

func (s *SystemSettingSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *SystemSettingSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE system_settings CASCADE`)
	s.Require().NoError(err)

	s.cmd = NewCommand(s.Pool, systemsettingrepo.NewPostgres(s.Pool))
	s.qry = NewQuery(s.Pool, systemsettingdb.New())
}

func (s *SystemSettingSuite) TestGet_ReturnsNilBeforeAnythingIsSaved() {
	out, err := s.qry.GetSystemSetting(s.Ctx, testOrgID, domain.TypeNinjavanAccessToken)
	s.Require().NoError(err)
	s.Nil(out)
}

func (s *SystemSettingSuite) TestSave_CreatesTheRowOnFirstUse() {
	out, err := s.cmd.SaveSystemSetting(s.Ctx, domain.SaveSystemSettingInput{
		OrgID:       testOrgID,
		SettingType: domain.TypeNinjavanAccessToken,
		AccessToken: "njv-token-1",
	})
	s.Require().NoError(err)
	s.Equal("njv-token-1", out.AccessToken)

	var token, settingType string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT access_token, setting_type::text FROM system_settings WHERE id = $1`, out.ID,
	).Scan(&token, &settingType))
	s.Equal("njv-token-1", token)
	s.Equal("NINJAVAN_ACCESS_TOKEN", settingType)
}

// The point of the (org_id, setting_type) unique index: re-saving rotates the
// token in place instead of accumulating rows.
func (s *SystemSettingSuite) TestSave_ReplacesTheTokenInPlace() {
	first, err := s.cmd.SaveSystemSetting(s.Ctx, domain.SaveSystemSettingInput{
		OrgID:       testOrgID,
		SettingType: domain.TypeNinjavanAccessToken,
		AccessToken: "njv-token-1",
	})
	s.Require().NoError(err)

	second, err := s.cmd.SaveSystemSetting(s.Ctx, domain.SaveSystemSettingInput{
		OrgID:       testOrgID,
		SettingType: domain.TypeNinjavanAccessToken,
		AccessToken: "njv-token-2",
	})
	s.Require().NoError(err)
	s.Equal(first.ID, second.ID, "the save must reuse the row, not insert a second one")
	s.Equal("njv-token-2", second.AccessToken)
	s.EqualValues(first.Version+1, second.Version)

	var count int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT COUNT(*) FROM system_settings WHERE org_id = $1`, testOrgID,
	).Scan(&count))
	s.Equal(1, count)
}

func (s *SystemSettingSuite) TestSave_KeepsOneRowPerCarrier() {
	njv, err := s.cmd.SaveSystemSetting(s.Ctx, domain.SaveSystemSettingInput{
		OrgID:       testOrgID,
		SettingType: domain.TypeNinjavanAccessToken,
		AccessToken: "njv-token",
	})
	s.Require().NoError(err)

	aha, err := s.cmd.SaveSystemSetting(s.Ctx, domain.SaveSystemSettingInput{
		OrgID:       testOrgID,
		SettingType: domain.TypeAhamoveAccessToken,
		AccessToken: "aha-token",
	})
	s.Require().NoError(err)
	s.NotEqual(njv.ID, aha.ID)

	got, err := s.qry.GetSystemSetting(s.Ctx, testOrgID, domain.TypeAhamoveAccessToken)
	s.Require().NoError(err)
	s.Equal("aha-token", got.AccessToken)
}

func (s *SystemSettingSuite) TestSave_IsIsolatedPerOrg() {
	_, err := s.cmd.SaveSystemSetting(s.Ctx, domain.SaveSystemSettingInput{
		OrgID:       testOrgID,
		SettingType: domain.TypeNinjavanAccessToken,
		AccessToken: "njv-token-a",
	})
	s.Require().NoError(err)

	_, err = s.cmd.SaveSystemSetting(s.Ctx, domain.SaveSystemSettingInput{
		OrgID:       "another-org",
		SettingType: domain.TypeNinjavanAccessToken,
		AccessToken: "njv-token-b",
	})
	s.Require().NoError(err)

	mine, err := s.qry.GetSystemSetting(s.Ctx, testOrgID, domain.TypeNinjavanAccessToken)
	s.Require().NoError(err)
	s.Equal("njv-token-a", mine.AccessToken)

	other, err := s.qry.GetSystemSetting(s.Ctx, "another-org", domain.TypeNinjavanAccessToken)
	s.Require().NoError(err)
	s.Equal("njv-token-b", other.AccessToken)
}

func (s *SystemSettingSuite) TestSave_RejectsAnUnknownCarrier() {
	out, err := s.cmd.SaveSystemSetting(s.Ctx, domain.SaveSystemSettingInput{
		OrgID:       testOrgID,
		SettingType: domain.Type("GHTK_ACCESS_TOKEN"),
		AccessToken: "t",
	})
	s.Require().Error(err)
	s.Nil(out)
}
