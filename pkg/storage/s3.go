package storage

import (
	"context"
	"doc-manager/configs"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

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

func NewStorage(conf *configs.S3Conf, bucket string) *S3Storage {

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

	return nil
}

func (s *S3Storage) ObjectExists(ctx context.Context, bucket, key string) (bool, error) {
	operationStr := fmt.Sprintf("verifying the existence of an object with key %s in bucket %s", key, bucket)

	if bucket == "" {
		msg := "bucket name is not set"
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return false, errors.New(msg)
	}

	if !s.BucketExists(ctx, bucket) {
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
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(fmt.Sprintf("error checking the existence of the object key: %s", err.Error()))
		return nil, fmt.Errorf("error checking the existence of the object key: %w", err)
	} else if !exist {
		msg := fmt.Sprintf("object witch key %s is not found in bucket %s", key, bucket)
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return nil, errors.New(msg)
	}

	input := &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}

	result, err := s.client.HeadObject(ctx, input)
	if err != nil {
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

	if bucket == "" {
		msg := "bucket name is not set"
		s.logger.Error().Timestamp().Str("operation", operationStr).Msg(msg)
		return nil, errors.New(msg)
	}

	if !s.BucketExists(ctx, bucket) {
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

func (s *S3Storage) UploadObject(ctx context.Context, bucket, key, filePath string, contentType string) (string, error) {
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

	return key, nil
}

func (s *S3Storage) DownloadObject(ctx context.Context, bucket, key, filePath string) error {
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

	return err
}

func (s *S3Storage) BucketExists(ctx context.Context, bucket string) bool {
	input := &s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	}

	_, err := s.client.HeadBucket(ctx, input)
	if err != nil {
		return false
	}

	return true
}
