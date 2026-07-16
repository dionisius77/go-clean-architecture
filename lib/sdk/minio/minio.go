package minio

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	miniogo "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Config struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	UseSSL    bool
	Region    string
	Bucket    string
}

type Client struct {
	cfg    *Config
	client *miniogo.Client
}

type UploadInput struct {
	ObjectName  string
	Reader      io.Reader
	Size        int64
	ContentType string
	Metadata    map[string]string
}

func New(cfg *Config) (*Client, error) {
	if cfg == nil {
		return nil, errors.New("minio config is required")
	}
	if strings.TrimSpace(cfg.Endpoint) == "" {
		return nil, errors.New("minio endpoint is required")
	}
	if strings.TrimSpace(cfg.AccessKey) == "" {
		return nil, errors.New("minio access key is required")
	}
	if strings.TrimSpace(cfg.SecretKey) == "" {
		return nil, errors.New("minio secret key is required")
	}
	if strings.TrimSpace(cfg.Bucket) == "" {
		return nil, errors.New("minio bucket is required")
	}

	client, err := miniogo.New(cfg.Endpoint, &miniogo.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, err
	}

	return &Client{
		cfg:    cfg,
		client: client,
	}, nil
}

func (c *Client) Upload(ctx context.Context, input *UploadInput) (*miniogo.UploadInfo, error) {
	if c == nil || c.client == nil {
		return nil, errors.New("minio client is not initialized")
	}
	if input == nil {
		return nil, errors.New("upload input is required")
	}
	if strings.TrimSpace(input.ObjectName) == "" {
		return nil, errors.New("object name is required")
	}
	if input.Reader == nil {
		return nil, errors.New("reader is required")
	}
	if input.Size < 0 {
		return nil, errors.New("size cannot be negative")
	}

	contentType := input.ContentType
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/octet-stream"
	}

	result, err := c.client.PutObject(ctx, c.cfg.Bucket, input.ObjectName, input.Reader, input.Size, miniogo.PutObjectOptions{
		ContentType:  contentType,
		UserMetadata: input.Metadata,
	})
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) UploadBytes(ctx context.Context, objectName string, payload []byte, contentType string, metadata map[string]string) (*miniogo.UploadInfo, error) {
	return c.Upload(ctx, &UploadInput{
		ObjectName:  objectName,
		Reader:      bytes.NewReader(payload),
		Size:        int64(len(payload)),
		ContentType: contentType,
		Metadata:    metadata,
	})
}

func (c *Client) EnsureBucket(ctx context.Context) error {
	if c == nil || c.client == nil {
		return errors.New("minio client is not initialized")
	}

	exists, err := c.client.BucketExists(ctx, c.cfg.Bucket)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	return c.client.MakeBucket(ctx, c.cfg.Bucket, miniogo.MakeBucketOptions{
		Region: c.cfg.Region,
	})
}

func (c *Client) RemoveObject(ctx context.Context, objectName string) error {
	if c == nil || c.client == nil {
		return errors.New("minio client is not initialized")
	}
	if strings.TrimSpace(objectName) == "" {
		return errors.New("object name is required")
	}

	return c.client.RemoveObject(ctx, c.cfg.Bucket, objectName, miniogo.RemoveObjectOptions{})
}

func (c *Client) ObjectPath(objectName string) string {
	return fmt.Sprintf("%s/%s", c.cfg.Bucket, strings.TrimLeft(objectName, "/"))
}

func (c *Client) Bucket() string {
	return c.cfg.Bucket
}

type ObjectInfo struct {
	Key         string
	Size        int64
	ContentType string
	Metadata    map[string]string
}

func (c *Client) StatObject(ctx context.Context, objectName string) (*ObjectInfo, error) {
	if c == nil || c.client == nil {
		return nil, errors.New("minio client is not initialized")
	}

	info, err := c.client.StatObject(ctx, c.cfg.Bucket, objectName, miniogo.StatObjectOptions{})
	if err != nil {
		return nil, err
	}

	return &ObjectInfo{
		Key:         info.Key,
		Size:        info.Size,
		ContentType: info.ContentType,
		Metadata:    info.UserMetadata,
	}, nil
}
