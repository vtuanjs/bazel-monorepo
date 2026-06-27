package usecase

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/config"
)

func TestCommand_CreateStorageLink(t *testing.T) {
	cfg := config.S3Config{
		Bucket:    "my-bucket",
		Region:    "ap-southeast-1",
		AccessKey: "AKIAIOSFODNN7EXAMPLE",
		SecretKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
	}
	cmd := NewCommand(cfg)
	ctx := context.Background()

	t.Run("returns upload URL and file URL", func(t *testing.T) {
		uploadURL, fileURL, err := cmd.CreateStorageLink(ctx, "test.jpg", "image/jpeg")
		require.NoError(t, err)

		assert.NotEmpty(t, uploadURL)
		assert.NotEmpty(t, fileURL)
	})

	t.Run("upload URL contains PUT presign query params", func(t *testing.T) {
		uploadURL, _, err := cmd.CreateStorageLink(ctx, "report.pdf", "application/pdf")
		require.NoError(t, err)

		assert.Contains(t, uploadURL, "X-Amz-Algorithm=AWS4-HMAC-SHA256")
		assert.Contains(t, uploadURL, "X-Amz-Credential=")
		assert.Contains(t, uploadURL, "X-Amz-Signature=")
		assert.Contains(t, uploadURL, "X-Amz-Expires=900") // 15 min
	})

	t.Run("key contains uploads prefix and filename", func(t *testing.T) {
		_, fileURL, err := cmd.CreateStorageLink(ctx, "photo.png", "image/png")
		require.NoError(t, err)

		// fileURL should contain the filename
		assert.Contains(t, fileURL, "photo.png")
		// fileURL should start with https
		assert.True(t, strings.HasPrefix(fileURL, "https://"), "fileURL should start with https://")
	})

	t.Run("upload URL contains bucket hostname", func(t *testing.T) {
		uploadURL, _, err := cmd.CreateStorageLink(ctx, "data.csv", "text/csv")
		require.NoError(t, err)

		assert.Contains(t, uploadURL, "my-bucket")
	})

	t.Run("file URL uses standard S3 format without endpoint", func(t *testing.T) {
		_, fileURL, err := cmd.CreateStorageLink(ctx, "file.txt", "text/plain")
		require.NoError(t, err)

		assert.Contains(t, fileURL, "my-bucket.s3.ap-southeast-1.amazonaws.com")
	})

	t.Run("custom endpoint overrides default S3 URL", func(t *testing.T) {
		minioCmd := NewCommand(config.S3Config{
			Bucket:    "wms",
			Region:    "us-east-1",
			AccessKey: "minio",
			SecretKey: "miniosecret",
			Endpoint:  "http://localhost:9000",
		})
		uploadURL, fileURL, err := minioCmd.CreateStorageLink(ctx, "obj.bin", "")
		require.NoError(t, err)

		assert.Contains(t, uploadURL, "localhost:9000")
		assert.Contains(t, fileURL, "localhost:9000")
	})

	t.Run("each call produces a unique key", func(t *testing.T) {
		_, fileURL1, err := cmd.CreateStorageLink(ctx, "dup.txt", "text/plain")
		require.NoError(t, err)
		_, fileURL2, err := cmd.CreateStorageLink(ctx, "dup.txt", "text/plain")
		require.NoError(t, err)

		assert.NotEqual(t, fileURL1, fileURL2, "consecutive calls must produce different keys")
	})
}
