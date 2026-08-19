package main

import (
	"doc-manager/configs"
	"doc-manager/pkg/logger"
	"doc-manager/pkg/storage"
	"net/http"
)

func app(envFile string) http.Handler {
	conf := configs.LoadConfig(envFile)
	logger := logger.NewLogger(&conf.Logger)
	s3Client := storage.NewStorage(&conf.Storage, logger)

}

func main() {
	stack := app(".env")

}
