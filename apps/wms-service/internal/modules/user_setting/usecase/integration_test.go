//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/domain"
	usersettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

const (
	testOrgID  = "org-user-setting-test"
	testUserID = "user-1"
)

type UserSettingSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
}

func TestUserSettingSuite(t *testing.T) {
	suite.Run(t, new(UserSettingSuite))
}

func (s *UserSettingSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *UserSettingSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE user_settings CASCADE`)
	s.Require().NoError(err)

	s.cmd = NewCommand(s.Pool)
	s.qry = NewQuery(s.Pool, usersettingdb.New())
}

func (s *UserSettingSuite) TestGet_ReturnsNilBeforeAnythingIsSaved() {
	out, err := s.qry.GetUserSetting(s.Ctx, testOrgID, testUserID)
	s.Require().NoError(err)
	s.Nil(out)
}

func (s *UserSettingSuite) TestSet_CreatesTheDocumentOnFirstUse() {
	out, err := s.cmd.SetUserSetting(s.Ctx, domain.SetUserSettingInput{
		OrgID: testOrgID, UserID: testUserID, Key: "theme", Data: []byte(`"dark"`),
	})
	s.Require().NoError(err)
	s.JSONEq(`{"theme":"dark"}`, string(out.Setting))

	got, err := s.qry.GetUserSetting(s.Ctx, testOrgID, testUserID)
	s.Require().NoError(err)
	s.Equal(out.ID, got.ID)
}

// The whole point of the single-statement upsert: writing one key must not
// clobber the others.
func (s *UserSettingSuite) TestSet_MergesKeysInsteadOfReplacing() {
	_, err := s.cmd.SetUserSetting(s.Ctx, domain.SetUserSettingInput{
		OrgID: testOrgID, UserID: testUserID, Key: "theme", Data: []byte(`"dark"`),
	})
	s.Require().NoError(err)

	out, err := s.cmd.SetUserSetting(s.Ctx, domain.SetUserSettingInput{
		OrgID: testOrgID, UserID: testUserID, Key: "columns", Data: []byte(`["a","b"]`),
	})
	s.Require().NoError(err)
	s.JSONEq(`{"theme":"dark","columns":["a","b"]}`, string(out.Setting))
}

func (s *UserSettingSuite) TestSet_OverwritesTheSameKey() {
	_, err := s.cmd.SetUserSetting(s.Ctx, domain.SetUserSettingInput{
		OrgID: testOrgID, UserID: testUserID, Key: "theme", Data: []byte(`"dark"`),
	})
	s.Require().NoError(err)

	out, err := s.cmd.SetUserSetting(s.Ctx, domain.SetUserSettingInput{
		OrgID: testOrgID, UserID: testUserID, Key: "theme", Data: []byte(`"light"`),
	})
	s.Require().NoError(err)
	s.JSONEq(`{"theme":"light"}`, string(out.Setting))
	s.EqualValues(2, out.Version)
}

func (s *UserSettingSuite) TestSet_KeepsOneDocumentPerUser() {
	first, err := s.cmd.SetUserSetting(s.Ctx, domain.SetUserSettingInput{
		OrgID: testOrgID, UserID: testUserID, Key: "a", Data: []byte(`1`),
	})
	s.Require().NoError(err)

	second, err := s.cmd.SetUserSetting(s.Ctx, domain.SetUserSettingInput{
		OrgID: testOrgID, UserID: testUserID, Key: "b", Data: []byte(`2`),
	})
	s.Require().NoError(err)
	s.Equal(first.ID, second.ID, "the upsert must reuse the row, not insert a second one")
}

func (s *UserSettingSuite) TestSet_IsIsolatedPerUserAndOrg() {
	_, err := s.cmd.SetUserSetting(s.Ctx, domain.SetUserSettingInput{
		OrgID: testOrgID, UserID: testUserID, Key: "theme", Data: []byte(`"dark"`),
	})
	s.Require().NoError(err)

	_, err = s.cmd.SetUserSetting(s.Ctx, domain.SetUserSettingInput{
		OrgID: testOrgID, UserID: "user-2", Key: "theme", Data: []byte(`"light"`),
	})
	s.Require().NoError(err)

	mine, err := s.qry.GetUserSetting(s.Ctx, testOrgID, testUserID)
	s.Require().NoError(err)
	s.JSONEq(`{"theme":"dark"}`, string(mine.Setting))

	// Same user id in a different org is a different document.
	other, err := s.qry.GetUserSetting(s.Ctx, "another-org", testUserID)
	s.Require().NoError(err)
	s.Nil(other)
}
