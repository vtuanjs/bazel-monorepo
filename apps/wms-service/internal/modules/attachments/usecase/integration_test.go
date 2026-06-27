//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	attachrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/repository"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type AttachmentSuite struct {
	testutil.DBSuite
	cmd *Command
}

func TestAttachmentSuite(t *testing.T) {
	suite.Run(t, new(AttachmentSuite))
}

func (s *AttachmentSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *AttachmentSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE attachments CASCADE`)
	s.Require().NoError(err)
	repo := attachrepo.NewPostgres()
	s.cmd = NewCommand(s.Pool, repo)
}

func (s *AttachmentSuite) TestReplaceAttachments_AttachThreeRows() {
	items := []domain.AttachmentInput{
		{URL: "https://example.com/a.pdf", Name: "a.pdf"},
		{URL: "https://example.com/b.png", Name: "b.png"},
		{URL: "https://example.com/c.jpg", Name: "c.jpg"},
	}

	out, err := s.cmd.ReplaceAttachments(s.Ctx, "org-1", "ref-1", "PURCHASE_ORDER", items)

	s.Require().NoError(err)
	s.Require().Len(out, 3)
	s.Equal(0, out[0].Seq)
	s.Equal("a.pdf", out[0].Name)
	s.Equal(1, out[1].Seq)
	s.Equal("b.png", out[1].Name)
	s.Equal(2, out[2].Seq)
	s.Equal("c.jpg", out[2].Name)

	// Verify rows persisted — read back via s.Tx (uncommitted write)
	listed, err := s.cmd.ListAttachments(s.Ctx, "org-1", "ref-1", "PURCHASE_ORDER")
	s.Require().NoError(err)
	s.Require().Len(listed, 3)
	s.Equal("a.pdf", listed[0].Name)
	s.Equal("b.png", listed[1].Name)
	s.Equal("c.jpg", listed[2].Name)
}

func (s *AttachmentSuite) TestReplaceAttachments_ReplacesExisting() {
	// Insert 3 attachments first
	first := []domain.AttachmentInput{
		{URL: "https://example.com/x.pdf", Name: "x.pdf"},
		{URL: "https://example.com/y.pdf", Name: "y.pdf"},
		{URL: "https://example.com/z.pdf", Name: "z.pdf"},
	}
	_, err := s.cmd.ReplaceAttachments(s.Ctx, "org-1", "ref-2", "PURCHASE_ORDER", first)
	s.Require().NoError(err)

	// Replace with only 2 new attachments
	second := []domain.AttachmentInput{
		{URL: "https://example.com/new1.pdf", Name: "new1.pdf"},
		{URL: "https://example.com/new2.pdf", Name: "new2.pdf"},
	}
	out, err := s.cmd.ReplaceAttachments(s.Ctx, "org-1", "ref-2", "PURCHASE_ORDER", second)

	s.Require().NoError(err)
	s.Require().Len(out, 2)

	// List must return exactly 2 new rows in seq order
	listed, err := s.cmd.ListAttachments(s.Ctx, "org-1", "ref-2", "PURCHASE_ORDER")
	s.Require().NoError(err)
	s.Require().Len(listed, 2)
	s.Equal(0, listed[0].Seq)
	s.Equal("new1.pdf", listed[0].Name)
	s.Equal(1, listed[1].Seq)
	s.Equal("new2.pdf", listed[1].Name)
}
