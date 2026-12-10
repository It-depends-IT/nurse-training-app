package storage

import (
	"backend/shared/config"
	"backend/shared/resilience"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

var ErrNotFound = errors.New("object not found")

var storagePolicy = resilience.Options{
	Timeout:          20 * time.Second,
	FailureThreshold: 5,
	OpenDelay:        30 * time.Second,
	IsFailure:        func(err error) bool { return !errors.Is(err, ErrNotFound) },
}

type Storage struct {
	Client       *s3.Client
	Bucket       string
	guard        *resilience.Guard
	presign      *s3.PresignClient
	cacheControl string
}

func New(ctx context.Context, cfg config.S3Config, logger *slog.Logger) (*Storage, error) {
	if cfg.Bucket == "" {
		return nil, errors.New("S3_BUCKET is not set")
	}
	return newStorage(ctx, "s3", cfg, logger)
}

func newStorage(ctx context.Context, name string, cfg config.S3Config, logger *slog.Logger) (*Storage, error) {

	opts := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(cfg.Region),
	}
	if cfg.AccessKeyID != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("load s3 config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if cfg.Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
		}
		o.UsePathStyle = cfg.UsePathStyle
	})

	publicEndpoint := cfg.PublicEndpoint
	if publicEndpoint == "" {
		publicEndpoint = cfg.Endpoint
	}
	publicClient := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if publicEndpoint != "" {
			o.BaseEndpoint = aws.String(publicEndpoint)
		}
		o.UsePathStyle = cfg.UsePathStyle
	})

	return &Storage{
		Client:  client,
		Bucket:  cfg.Bucket,
		guard:   resilience.NewGuard(name, logger, storagePolicy),
		presign: s3.NewPresignClient(publicClient),
	}, nil
}

func (s *Storage) EnsureBucket(ctx context.Context) error {
	_, err := s.Client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(s.Bucket)})
	if err == nil {
		return nil
	}

	var notFound *types.NotFound
	if !errors.As(err, &notFound) {
		return fmt.Errorf("check bucket %s: %w", s.Bucket, err)
	}

	if _, err := s.Client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(s.Bucket)}); err != nil {
		return fmt.Errorf("create bucket %s: %w", s.Bucket, err)
	}

	return nil
}

func (s *Storage) Available() bool {
	return s.guard.Available()
}

func (s *Storage) WaitUntilAvailable(ctx context.Context) error {
	return s.guard.WaitUntilAvailable(ctx)
}

func (s *Storage) Put(ctx context.Context, key string, contentType string, data []byte) error {
	return s.guard.Run(ctx, func(ctx context.Context) error {
		return s.put(ctx, key, contentType, data)
	})
}

func (s *Storage) put(ctx context.Context, key string, contentType string, data []byte) error {
	input := &s3.PutObjectInput{
		Bucket:        aws.String(s.Bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(data),
		ContentLength: aws.Int64(int64(len(data))),
		ContentType:   aws.String(contentType),
	}
	if s.cacheControl != "" {
		input.CacheControl = aws.String(s.cacheControl)
	}
	_, err := s.Client.PutObject(ctx, input)
	if err != nil {
		return fmt.Errorf("put %s: %w", key, err)
	}

	return nil
}

func (s *Storage) Get(ctx context.Context, key string) ([]byte, error) {
	return resilience.Get(ctx, s.guard, func(ctx context.Context) ([]byte, error) {
		return s.get(ctx, key)
	})
}

func (s *Storage) get(ctx context.Context, key string) ([]byte, error) {
	object, err := s.Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(key),
	})
	var noSuchKey *types.NoSuchKey
	if errors.As(err, &noSuchKey) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", key, err)
	}
	defer object.Body.Close()

	data, err := io.ReadAll(object.Body)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", key, err)
	}

	return data, nil
}

func (s *Storage) Delete(ctx context.Context, key string) error {
	return s.guard.Run(ctx, func(ctx context.Context) error {
		return s.delete(ctx, key)
	})
}

func (s *Storage) delete(ctx context.Context, key string) error {
	_, err := s.Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("delete %s: %w", key, err)
	}

	return nil
}

type PresignGetOptions struct {
	SignedAt     time.Time
	Expires      time.Duration
	CacheControl string
}

func (s *Storage) PresignGet(ctx context.Context, key string, opts PresignGetOptions) (string, error) {
	input := &s3.GetObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(key),
	}
	if opts.CacheControl != "" {
		input.ResponseCacheControl = aws.String(opts.CacheControl)
	}

	req, err := s.presign.PresignGetObject(ctx, input, s3.WithPresignExpires(opts.Expires), func(o *s3.PresignOptions) {
		if !opts.SignedAt.IsZero() {
			o.Presigner = fixedTimePresigner{inner: o.Presigner, signedAt: opts.SignedAt.UTC()}
		}
	})
	if err != nil {
		return "", fmt.Errorf("presign %s: %w", key, err)
	}

	return req.URL, nil
}

type fixedTimePresigner struct {
	inner    s3.HTTPPresignerV4
	signedAt time.Time
}

func (p fixedTimePresigner) PresignHTTP(
	ctx context.Context, credentials aws.Credentials, r *http.Request,
	payloadHash string, service string, region string, _ time.Time,
	optFns ...func(*v4.SignerOptions),
) (string, http.Header, error) {
	return p.inner.PresignHTTP(ctx, credentials, r, payloadHash, service, region, p.signedAt, optFns...)
}
