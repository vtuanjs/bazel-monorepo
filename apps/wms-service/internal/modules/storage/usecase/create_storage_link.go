package usecase

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/config"
)

const presignTTL = 15 * time.Minute

// Command holds the dependencies needed to generate presigned upload URLs.
type Command struct {
	bucket    string
	region    string
	accessKey string
	secretKey string
	// endpoint overrides the default AWS S3 endpoint for S3-compatible stores.
	endpoint string
}

// NewCommand constructs a Command from the given S3 config.
func NewCommand(cfg config.S3Config) *Command {
	return &Command{
		bucket:    cfg.Bucket,
		region:    cfg.Region,
		accessKey: cfg.AccessKey,
		secretKey: cfg.SecretKey,
		endpoint:  cfg.Endpoint,
	}
}

// CreateStorageLink generates a presigned PUT URL for uploading a file to S3.
// It returns the upload URL (valid for 15 minutes) and the permanent file URL.
func (c *Command) CreateStorageLink(_ context.Context, fileName, contentType string) (uploadURL, fileURL string, err error) {
	key := "uploads/" + uuid.New().String() + "/" + fileName

	now := time.Now().UTC()
	datestamp := now.Format("20060102")
	amzdate := now.Format("20060102T150405Z")
	expires := int(presignTTL.Seconds())

	host := c.host()
	credentialScope := datestamp + "/" + c.region + "/s3/aws4_request"
	credential := c.accessKey + "/" + credentialScope

	signedHeaders := "host"
	queryParams := url.Values{}
	queryParams.Set("X-Amz-Algorithm", "AWS4-HMAC-SHA256")
	queryParams.Set("X-Amz-Credential", credential)
	queryParams.Set("X-Amz-Date", amzdate)
	queryParams.Set("X-Amz-Expires", fmt.Sprintf("%d", expires))
	queryParams.Set("X-Amz-SignedHeaders", signedHeaders)
	if contentType != "" {
		queryParams.Set("response-content-type", contentType)
	}

	canonicalURI := "/" + key
	canonicalQueryString := strings.ReplaceAll(queryParams.Encode(), "+", "%20")
	canonicalHeaders := "host:" + host + "\n"
	canonicalRequest := strings.Join([]string{
		"PUT",
		canonicalURI,
		canonicalQueryString,
		canonicalHeaders,
		signedHeaders,
		"UNSIGNED-PAYLOAD",
	}, "\n")

	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzdate,
		credentialScope,
		hashSHA256(canonicalRequest),
	}, "\n")

	signingKey := c.deriveSigningKey(datestamp)
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))

	queryParams.Set("X-Amz-Signature", signature)

	scheme := "https"
	rawURL := scheme + "://" + host + canonicalURI + "?" + strings.ReplaceAll(queryParams.Encode(), "+", "%20")

	var fURL string
	if c.endpoint != "" {
		fURL = scheme + "://" + host + "/" + key
	} else {
		fURL = fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", c.bucket, c.region, key)
	}

	return rawURL, fURL, nil
}

// host returns the S3 endpoint host for the bucket.
func (c *Command) host() string {
	if c.endpoint != "" {
		ep := strings.TrimPrefix(c.endpoint, "https://")
		ep = strings.TrimPrefix(ep, "http://")
		return ep + "/" + c.bucket
	}
	return c.bucket + ".s3." + c.region + ".amazonaws.com"
}

// deriveSigningKey derives the AWS4 signing key for the given date.
func (c *Command) deriveSigningKey(datestamp string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+c.secretKey), datestamp)
	kRegion := hmacSHA256(kDate, c.region)
	kService := hmacSHA256(kRegion, "s3")
	kSigning := hmacSHA256(kService, "aws4_request")
	return kSigning
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

func hashSHA256(data string) string {
	h := sha256.Sum256([]byte(data))
	return hex.EncodeToString(h[:])
}
