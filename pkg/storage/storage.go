package storage

import (
	"context"
	"io"
	"time"
)

// ObjectInfo содержит метаданные объекта
type ObjectInfo struct {
	Key          string
	Size         int64
	LastModified time.Time
	ETag         string
	ContentType  string
}

// StorageInterface - универсальный интерфейс для работы с хранилищем
type StorageInterface interface {
	// Базовые операции
	PutObject(ctx context.Context, bucket, key string, reader io.Reader, contentType string) (string, error)
	GetObject(ctx context.Context, bucket, key string) (io.ReadCloser, error)
	DeleteObject(ctx context.Context, bucket, key string) error
	ObjectExists(ctx context.Context, bucket, key string) (bool, error)
	ObjectInfo(ctx context.Context, bucket, key string) (*ObjectInfo, error)
	ListObjects(ctx context.Context, bucket, prefix string) ([]ObjectInfo, error)

	// Дополнительные операции
	UploadObject(ctx context.Context, bucket, key, filePath string, contentType string) (string, error)
	DownloadObject(ctx context.Context, bucket, key, filePath string) error
	ObjectURL(ctx context.Context, bucket, key string, expiry time.Duration) (string, error)
	CopyObject(ctx context.Context, srcBucket, srcKey, dstBucket, dstKey string) error

	// Управление бакетами
	CreateBucket(ctx context.Context, bucket string) error
	DeleteBucket(ctx context.Context, bucket string) error
	BucketExists(ctx context.Context, bucket string) (bool, error)

	// Закрытие соединения
	Close() error
}
