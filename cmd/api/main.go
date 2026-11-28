package main

import (
	"context"
	"log"

	"github.com/surafelbkassa/go-distributed-job-queue/internal/api"
	"github.com/surafelbkassa/go-distributed-job-queue/internal/config"
	infrastructure "github.com/surafelbkassa/go-distributed-job-queue/internal/infrastructure"
	repository "github.com/surafelbkassa/go-distributed-job-queue/internal/repository"
	"github.com/surafelbkassa/go-distributed-job-queue/internal/usecase"
)

func main() {
	cfg := config.Load()

	rdb := infrastructure.NewRedisClient(cfg.RedisAddr)
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("redis unreachable: %v", err)
	}

	q := repository.NewRedisQueue(rdb)
	svc := usecase.NewJobService(q)
	router := api.NewRouter(api.NewHandler(svc))

	log.Fatal(router.Run(cfg.HTTPAddr))
}
