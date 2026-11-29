package usecase

import (
	"context"

	"github.com/surafelbkassa/go-distributed-job-queue/internal/domain"
)

type JobService struct {
	q domain.Queue
}

func NewJobService(q domain.Queue) *JobService { return &JobService{q: q} }

func (s *JobService) Enqueue(ctx context.Context, jobType, name string, payload []byte,
	maxAttempts int, idemKey string) (id string, created bool, err error) {
	return s.q.Enqueue(ctx, domain.NewJob(jobType, name, payload, maxAttempts), idemKey)
}

func (s *JobService) Get(ctx context.Context, id string) (*domain.Job, error) {
	return s.q.Get(ctx, id)
}

func (s *JobService) Dead(ctx context.Context, limit int) ([]domain.Job, error) {
	return s.q.ListDead(ctx, limit)
}

func (s *JobService) Requeue(ctx context.Context, id string) (bool, error) {
	return s.q.RequeueDead(ctx, id)
}

func (s *JobService) Stats(ctx context.Context) (domain.Stats, error) {
	return s.q.Stats(ctx)
}
