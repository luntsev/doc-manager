package rustfs_storage

import (
	"context"
	"doc-manager/configs"
	"log"

	"github.com/Scorpio69t/rustfs-go"
	"github.com/Scorpio69t/rustfs-go/pkg/credentials"
)

type StorageClient struct {
	*rustfs.Client
}

func NewStorage(conf *configs.Config) *StorageClient {
	client, err := rustfs.New(conf.Storage.Url, &rustfs.Options{
		Credentials: credentials.NewStaticV4(conf.Storage.AccessKey, conf.Storage.SecretKey, ""),
		Secure:      false,
	})
	if err != nil {
		log.Printf("")
		panic(err)
	}

	ctx := context.Background()
	exist, err := client.Bucket().Exists(ctx, "raw-doc")
	if err != nil {

	}
	return &StorageClient{client}
}
