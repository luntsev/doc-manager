package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type S3Storage struct {
	client *s3.Client
	tm     *transfermanager.Client
	logger *zerolog.Logger
}

type S3Config struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Region    string
	UseSSL    bool
	PathStyle bool
	Timeout   string
}

func NewStorage(conf *S3Config, log *zerolog.Logger) *S3Storage {
	creds := credentials.NewStaticCredentialsProvider(
		conf.AccessKey,
		conf.SecretKey,
		"",
	)

	httpClient := &http.Client{
		Transport: &http.Transport{},
	}

	clientOptions := s3.Options{
		Region:       conf.Region,
		Credentials:  creds,
		HTTPClient:   httpClient,
		BaseEndpoint: &conf.Endpoint,
		UsePathStyle: conf.PathStyle,
	}

	client := s3.New(clientOptions)
	transfMgr := transfermanager.New(client)

	return &S3Storage{
		client: client,
		tm:     transfMgr,
		logger: log,
	}
}

func (s *S3Storage) PutObject(ctx context.Context, bucket, key string, reader io.Reader, contentType string) (string, error) {
	operationStr := fmt.Sprintf("puting a %s object to bucket %s with key %s", contentType, bucket, key)

	if key == "" {
		key = uuid.New().String()
		s.logger.Warn().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("key is not set, using %s", key))
	}

	if exist, err := s.ObjectExists(ctx, bucket, key); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error checking the existence of the object key: %s", err.Error()))
		return "", fmt.Errorf("error checking the existence of the object key: %w", err)
	} else if exist {
		oldKey := key
		key = uuid.New().String()
		s.logger.Warn().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("the object with key %s already exists in bucket %s, the object is saved under key %s", oldKey, bucket, key))
	}

	if contentType == "" {
		s.logger.Warn().Timestamp().Str("operation", operationStr).Msg("contentType is not set, using application/octet-stream")
		contentType = "application/octet-stream"
	}

	if _, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        reader,
		ContentType: &contentType,
	}); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error loading an object: %s", err.Error()))
		return "", fmt.Errorf("error loading an object: %w", err)
	}

	s.logger.Info().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("object %s was upload to bucket %s with key %s", contentType, bucket, key))

	return key, nil
}

func (s *S3Storage) GetObject(ctx context.Context, bucket, key string) (io.ReadCloser, error) {
	operationStr := fmt.Sprintf("geting an object with key %s from bucket %s", key, bucket)

	if exist, err := s.ObjectExists(ctx, bucket, key); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error checking the existence of the object key: %s", err.Error()))
		return nil, fmt.Errorf("error checking the existence of the object key: %w", err)
	} else if !exist {
		msg := fmt.Sprintf("object witch key %s is not found in bucket %s", key, bucket)
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return nil, errors.New(msg)
	}

	output, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error loading an object: %s", err.Error()))
		return nil, fmt.Errorf("error loading an object: %w", err)
	}

	return output.Body, nil
}

func (s *S3Storage) DeleteObject(ctx context.Context, bucket, key string) error {
	operationStr := fmt.Sprintf("deleting an object with key %s from bucket %s", key, bucket)

	if exist, err := s.ObjectExists(ctx, bucket, key); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error checking the existence of the object key: %s", err.Error()))
		return fmt.Errorf("error checking the existence of the object key: %w", err)
	} else if !exist {
		msg := fmt.Sprintf("object witch key %s is not found in bucket %s", key, bucket)
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return errors.New(msg)
	}

	if _, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error deleting an object: %s", err.Error()))
		return fmt.Errorf("error deleting an object: %w", err)
	}

	s.logger.Info().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("object with key %s was delete from bucket %s", key, bucket))

	return nil
}

func (s *S3Storage) ObjectExists(ctx context.Context, bucket, key string) (bool, error) {
	operationStr := fmt.Sprintf("verifying the existence of an object with key %s in bucket %s", key, bucket)

	if exist, err := s.BucketExists(ctx, bucket); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error checking the bucket %s: %s", bucket, err.Error()))
		return false, fmt.Errorf("error checking the bucket %s: %w", bucket, err)
	} else if !exist {
		msg := fmt.Sprintf("bucket %s is not found", bucket)
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return false, errors.New(msg)
	}

	if key == "" {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg("key is not set")
		return false, errors.New("key is not set")
	}

	input := &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}

	if _, err := s.client.HeadObject(ctx, input); err != nil {
		return false, nil
	}

	return true, nil
}

func (s *S3Storage) ObjectInfo(ctx context.Context, bucket, key string) (*ObjectInfo, error) {
	operationStr := fmt.Sprintf("getting information about an object with key %s from bucket %s", key, bucket)

	if exist, err := s.ObjectExists(ctx, bucket, key); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error checking the existence of the object with key: %s", err.Error()))
		return nil, fmt.Errorf("error checking the existence of the object with key: %w", err)
	} else if !exist {
		msg := fmt.Sprintf("object with key %s is not found in bucket %s", key, bucket)
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return nil, errors.New(msg)
	}

	input := &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}

	result, err := s.client.HeadObject(ctx, input)
	if err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("failed to get object info: %s", err.Error()))
		return nil, fmt.Errorf("failed to get object info: %w", err)
	}

	return &ObjectInfo{
		Key:          key,
		Size:         *result.ContentLength,
		LastModified: aws.ToTime(result.LastModified),
		ETag:         aws.ToString(result.ETag),
		ContentType:  aws.ToString(result.ContentType),
	}, nil
}

func (s *S3Storage) ListObjects(ctx context.Context, bucket, prefix string) ([]ObjectInfo, error) {
	operationStr := fmt.Sprintf("getting a list of objects with prefix %s from bucket %s", prefix, bucket)

	if exist, err := s.BucketExists(ctx, bucket); err != nil {
		msg := fmt.Sprintf("error checking the bucket %s", bucket)
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return nil, errors.New(msg)
	} else if !exist {
		msg := fmt.Sprintf("bucket %s is not found", bucket)
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return nil, errors.New(msg)
	}

	input := &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
		Prefix: aws.String(prefix),
	}

	var objects []ObjectInfo
	paginator := s3.NewListObjectsV2Paginator(s.client, input)

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("failed to list objects: %s", err.Error()))
			return nil, fmt.Errorf("failed to list objects: %w", err)
		}

		for _, obj := range page.Contents {
			objects = append(objects, ObjectInfo{
				Key:          aws.ToString(obj.Key),
				Size:         *obj.Size,
				LastModified: aws.ToTime(obj.LastModified),
				ETag:         aws.ToString(obj.ETag),
			})
		}
	}

	return objects, nil
}

func (s *S3Storage) UploadObject(ctx context.Context, bucket, key, filePath, contentType string) (string, error) {
	operationStr := fmt.Sprintf("uploading a %s object from file %s to bucket %s with key %s", contentType, filePath, bucket, key)

	if key == "" {
		key = uuid.New().String()
		s.logger.Warn().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("key is not set, using %s", key))
	}

	if exist, err := s.ObjectExists(ctx, bucket, key); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error checking the existence of the object key: %s", err.Error()))
		return "", fmt.Errorf("error checking the existence of the object key: %w", err)
	} else if exist {
		oldKey := key
		key = uuid.New().String()
		s.logger.Warn().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("the object with key %s already exists in bucket %s, the object is saved under key %s", oldKey, bucket, key))
	}

	if contentType == "" {
		s.logger.Warn().Timestamp().Str("operation", operationStr).Msg("contentType is not set, using application/octet-stream")
		contentType = "application/octet-stream"
	}

	file, err := os.Open(filePath)
	if err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error when opening a file: %s", err.Error()))
		return "", fmt.Errorf("error when opening a file: %w", err)
	}
	defer file.Close()

	if _, err := s.tm.UploadObject(ctx, &transfermanager.UploadObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(contentType),
	}); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error loading an object: %s", err.Error()))
		return "", fmt.Errorf("error loading an object: %w", err)
	}

	s.logger.Info().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("object from file %s was upload to bucket %s with key %s", filePath, bucket, key))

	return key, nil
}

func (s *S3Storage) DownloadObject(ctx context.Context, bucket, key, filePath, contentType string) error {
	operationStr := fmt.Sprintf("downloading an object with key %s from bucket %s to file %s", key, bucket, filePath)

	if exist, err := s.ObjectExists(ctx, bucket, key); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error checking the existence of the object key: %s", err.Error()))
		return fmt.Errorf("error checking the existence of the object key: %w", err)
	} else if !exist {
		msg := fmt.Sprintf("object witch key %s is not found in bucket %s", key, bucket)
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return errors.New(msg)
	}

	file, err := os.Create(filePath)
	if err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error when creating the file: %s", err.Error()))
		return fmt.Errorf("error when creating the file: %w", err)
	}
	defer file.Close()

	_, err = s.tm.DownloadObject(ctx, &transfermanager.DownloadObjectInput{
		Bucket:   aws.String(bucket),
		Key:      aws.String(key),
		WriterAt: file,
	})

	s.logger.Info().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("object with key %s from bucket %s was saved to file %s", key, bucket, filePath))

	return err
}

func (s *S3Storage) GetObjectURL(ctx context.Context, bucket, key string, expiry time.Duration) (string, error) {
	operationStr := fmt.Sprintf("generating a URL for an object with key %s in bucket %s", key, bucket)

	if exist, err := s.ObjectExists(ctx, bucket, key); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error checking the existence of the object key: %s", err.Error()))
		return "", fmt.Errorf("error checking the existence of the object key: %w", err)
	} else if !exist {
		msg := fmt.Sprintf("object witch key %s is not found in bucket %s", key, bucket)
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return "", errors.New(msg)
	}

	presignClient := s3.NewPresignClient(s.client)

	input := &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}

	result, err := presignClient.PresignGetObject(ctx, input, func(o *s3.PresignOptions) {
		o.Expires = expiry
	})
	if err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("failed to generate presigned URL: %s", err.Error()))
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	s.logger.Info().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("presigned URL generated successfully: %s", result.URL))

	return result.URL, nil
}

func (s *S3Storage) CopyObject(ctx context.Context, srcKey, srcBucket, dstKey, dstBucket string) error {
	operationStr := fmt.Sprintf("copying object with key %s from bucket %s to bucket %s wich key %s", srcKey, srcBucket, dstBucket, dstKey)

	if exist, err := s.ObjectExists(ctx, srcBucket, srcKey); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error checking the existence of the object key: %s", err.Error()))
		return fmt.Errorf("error checking the existence of the object key: %w", err)
	} else if !exist {
		msg := fmt.Sprintf("object witch key %s is not found in bucket %s", srcKey, srcBucket)
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return errors.New(msg)
	}

	if exist, err := s.ObjectExists(ctx, dstBucket, dstKey); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error checking the existence of the object key: %s", err.Error()))
		return fmt.Errorf("error checking the existence of the object key: %w", err)
	} else if exist {
		msg := fmt.Sprintf("object witch key %s alredy exist in bucket %s", dstKey, dstBucket)
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return errors.New(msg)
	}

	if _, err := s.client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     aws.String(dstBucket),
		Key:        aws.String(dstKey),
		CopySource: aws.String(srcBucket + "/" + srcKey),
	}); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("copy error: %s", err.Error()))
		return fmt.Errorf("copy error: %w", err)
	}

	s.logger.Info().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("object with key %s from bucket %s was copied to bucket %s with key %s", srcKey, srcBucket, dstBucket, dstKey))

	return nil
}

func (s *S3Storage) CreateBucket(ctx context.Context, bucket string) error {
	operationStr := fmt.Sprintf("creating new bucket %s", bucket)

	if exist, err := s.BucketExists(ctx, bucket); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error checking the bucket %s: %s", bucket, err.Error()))
		return fmt.Errorf("error checking the bucket %s: %s", bucket, err)
	} else if exist {
		msg := fmt.Sprintf("bucket %s alredy exist", bucket)
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return errors.New(msg)
	}

	input := &s3.CreateBucketInput{
		Bucket: aws.String(bucket),
	}

	if _, err := s.client.CreateBucket(ctx, input); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error with create new bucket %s", err.Error()))
		return fmt.Errorf("error with create new bucket %w", err)
	}

	s.logger.Info().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("new bucket %s was created", bucket))

	return nil
}

func (s *S3Storage) DeleteBucket(ctx context.Context, bucket string) error {
	operationStr := fmt.Sprintf("deletingbucket %s", bucket)

	if exist, err := s.BucketExists(ctx, bucket); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error checking the bucket %s: %s", bucket, err.Error()))
		return fmt.Errorf("error checking the bucket %s: %s", bucket, err)
	} else if !exist {
		msg := fmt.Sprintf("bucket %s not found", bucket)
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return errors.New(msg)
	}

	input := &s3.DeleteBucketInput{
		Bucket: aws.String(bucket),
	}

	if _, err := s.client.DeleteBucket(ctx, input); err != nil {
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error deleting bucket %s: %s", bucket, err.Error()))
		return fmt.Errorf("error deleting bucket %s: %s", bucket, err)
	}

	s.logger.Info().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("bucket %s was deleted", bucket))

	return nil
}

func (s *S3Storage) BucketExists(ctx context.Context, bucket string) (bool, error) {
	operationStr := fmt.Sprintf("verifying the existence bucket %s", bucket)

	if bucket == "" {
		msg := "bucket name is not set"
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return false, errors.New(msg)
	}

	input := &s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	}

	_, err := s.client.HeadBucket(ctx, input)
	if err != nil {
		return false, nil
	}

	return true, nil
}
