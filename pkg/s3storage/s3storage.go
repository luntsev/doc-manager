package s3storage

import (
	"context"
	"doc-manager/configs"
	"log"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Storage struct {
	client   *s3.Client
	transfer *transfermanager.Client
}

func NewStorage(conf *configs.S3Conf) *S3Storage {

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
	transferManager := transfermanager.New(client)

	return &S3Storage{
		client:   client,
		transfer: transferManager,
	}

	client, err := s3
	rustfs.New(conf.Endpoint, &rustfs.Options{
		Credentials: credentials.NewStaticV4(conf.AccessKey, conf.SecretKey, ""),
		Secure:      false,
	})
	if err != nil {
		log.Printf("")
		panic(err)
	}
	timeOut, _ := time.ParseDuration(conf.Timeout)
	ctx, _ := context.WithTimeout(context.Background(), timeOut)
	exist, err := client.Bucket().Exists(ctx, "raw-doc")
	if err != nil {

	}
	return &StorageClient{client}
}
