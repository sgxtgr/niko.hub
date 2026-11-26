package kim

import (
	"context"
	"errors"
	"io"
	"time"

	"niko-hub/core-service/internal/domain"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIO struct {
	client *minio.Client
	bucket string
}

func NewMinIO(endpoint, bucket, key, secret string, secure bool) (*MinIO, error) {
	client, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(key, secret, ""), Secure: secure})
	if err != nil {
		return nil, err
	}
	return &MinIO{client: client, bucket: bucket}, nil
}

func (m *MinIO) Get(ctx context.Context, version domain.TestVersion) (io.ReadCloser, error) {
	if version.Bucket != m.bucket || version.ObjectKey == "" || version.ObjectVersionID == "" || version.ObjectVersionID == "null" {
		return nil, errors.New("KIM object location does not reference an allowed immutable version")
	}
	openCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	object, err := m.client.GetObject(openCtx, version.Bucket, version.ObjectKey, minio.GetObjectOptions{VersionID: version.ObjectVersionID})
	if err != nil {
		cancel()
		return nil, err
	}
	return timedObject{ReadCloser: object, cancel: cancel}, nil
}

type timedObject struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (o timedObject) Close() error {
	defer o.cancel()
	return o.ReadCloser.Close()
}
