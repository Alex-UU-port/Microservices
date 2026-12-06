package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// IntegrationService — обёртка над S3-совместимым хранилищем (MinIO/RustFS).
// Используется для durable-хранения audit-логов.
type IntegrationService struct {
	client *minio.Client
	bucket string
}

// NewIntegrationService создаёт клиент, проверяет/создаёт бакет.
// endpoint — "localhost:9000" (без схемы!), useSSL=false для локальной разработки.
func NewIntegrationService(
	endpoint, accessKey, secretKey, bucket string,
	useSSL bool,
) (*IntegrationService, error) {
	cli, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio client: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	exists, err := cli.BucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("bucket exists check: %w", err)
	}
	if !exists {
		if err := cli.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			// гонка: другой процесс мог создать бакет параллельно
			var resp minio.ErrorResponse
			if errors.As(err, &resp) && resp.Code == "BucketAlreadyOwnedByYou" {
				log.Printf("bucket %q already exists (race), continuing", bucket)
			} else {
				return nil, fmt.Errorf("make bucket %q: %w", bucket, err)
			}
		} else {
			log.Printf("bucket %q created", bucket)
		}
	}

	return &IntegrationService{client: cli, bucket: bucket}, nil
}

// UploadAuditLog кладёт JSON-объект в бакет по ключу key.
func (s *IntegrationService) UploadAuditLog(ctx context.Context, key string, payload []byte) error {
	_, err := s.client.PutObject(
		ctx,
		s.bucket,
		key,
		bytes.NewReader(payload),
		int64(len(payload)),
		minio.PutObjectOptions{ContentType: "application/json"},
	)
	if err != nil {
		return fmt.Errorf("put object %q: %w", key, err)
	}
	return nil
}

// IsAvailable — быстрая проверка, что S3 жив. Пригодится для health-эндпоинта.
func (s *IntegrationService) IsAvailable(ctx context.Context) bool {
	_, err := s.client.BucketExists(ctx, s.bucket)
	return err == nil
}
