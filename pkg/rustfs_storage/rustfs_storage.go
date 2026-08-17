package rustfs_storage

import (
	"context"
	"doc-manager/configs"
	"log"
	"time"

	"github.com/Scorpio69t/rustfs-go"
	"github.com/Scorpio69t/rustfs-go/pkg/credentials"
)

type StorageClient struct {
	*rustfs.Client
}

func NewStorage(conf *configs.ConfRustFS) *StorageClient {
	client, err := rustfs.New(conf.Url, &rustfs.Options{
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
