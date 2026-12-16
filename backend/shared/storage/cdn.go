package storage

import (
	"backend/shared/config"
	"backend/shared/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"gorm.io/gorm"
)

const immutableCacheControl = "public, max-age=31536000, immutable"

type Links struct {
	base string
}

func NewLinks(publicURL string) (Links, error) {
	if publicURL == "" {
		return Links{}, errors.New("CDN_PUBLIC_URL is not set")
	}
	u, err := url.Parse(publicURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
		return Links{}, fmt.Errorf("CDN_PUBLIC_URL must be an absolute http(s) URL without a query, got %q", publicURL)
	}
	return Links{base: strings.TrimRight(publicURL, "/")}, nil
}

func (l Links) URL(key string) string {
	segments := strings.Split(key, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return l.base + "/" + strings.Join(segments, "/")
}

func (l Links) Register(db *gorm.DB) error {
	return db.Use(assetLinksPlugin{l})
}

type assetLinksPlugin struct{ Links }

func (assetLinksPlugin) Name() string { return models.AssetLinksPlugin }

func (assetLinksPlugin) Initialize(*gorm.DB) error { return nil }

type CDN struct {
	*Storage
	Links

	setPublicPolicy bool
}

func NewCDNReader(ctx context.Context, cfg config.CDNConfig, logger *slog.Logger) (*Storage, error) {
	if cfg.S3.Bucket == "" {
		return nil, errors.New("CDN_S3_BUCKET is not set")
	}
	return newStorage(ctx, "cdn", cfg.S3, logger)
}

func NewCDN(ctx context.Context, cfg config.CDNConfig, logger *slog.Logger) (*CDN, error) {
	if cfg.S3.Bucket == "" {
		return nil, errors.New("CDN_S3_BUCKET is not set")
	}
	links, err := NewLinks(cfg.PublicURL)
	if err != nil {
		return nil, err
	}

	files, err := newStorage(ctx, "cdn", cfg.S3, logger)
	if err != nil {
		return nil, err
	}
	files.cacheControl = immutableCacheControl

	return &CDN{Storage: files, Links: links, setPublicPolicy: cfg.SetPublicPolicy}, nil
}

func (c *CDN) Setup(ctx context.Context) error {
	if err := c.EnsureBucket(ctx); err != nil {
		return err
	}
	if !c.setPublicPolicy {
		return nil
	}

	policy, err := json.Marshal(map[string]any{
		"Version": "2012-10-17",
		"Statement": []map[string]any{{
			"Sid":       "PublicRead",
			"Effect":    "Allow",
			"Principal": map[string]any{"AWS": []string{"*"}},
			"Action":    []string{"s3:GetObject"},
			"Resource":  []string{"arn:aws:s3:::" + c.Bucket + "/*"},
		}},
	})
	if err != nil {
		return fmt.Errorf("encode policy for bucket %s: %w", c.Bucket, err)
	}

	_, err = c.Client.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(c.Bucket),
		Policy: aws.String(string(policy)),
	})
	if err != nil {
		return fmt.Errorf("set public-read policy on bucket %s: %w", c.Bucket, err)
	}

	return nil
}
