package main

import (
	"doc-manager/configs"
	"doc-manager/pkg/logger"
	"doc-manager/pkg/s3storage"
	"net/http"
)

func app(envFile string) http.Handler {
	conf := configs.LoadConfig(envFile)
	logger := logger.NewLogger(&conf.Logger)
	s3Client := s3storage.NewStorage(&conf.Storage)

}

func main() {
	stack := app(".env")

}
