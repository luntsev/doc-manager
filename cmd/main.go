package main

import (
	"doc-manager/configs"
	"doc-manager/pkg/rustfs_storage"
	"log"
	"net/http"
)

func app(envFile string) http.Handler {
	conf := configs.LoadConfig(envFile)
	rustClient := rustfs_storage.NewStorage(conf)
}

func main() {
	stack := app("../.env")

	if err != nil {
		log.Printf("Error init rustfs client: %s.", err.Error())
	}

}
