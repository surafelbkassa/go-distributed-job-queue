package usecase

import (
	"context"

	"github.com/surafelbkassa/go-distributed-job-queue/internal/domain"
)

type JobService struct {
	q domain.Queue
}

func NewJobService(q domain.Queue) *JobService { return &JobService{q: q} }

func (s *JobService) Enqueue(ctx context.Context, jobType, name string, payload []byte, maxAttempts int) (domain.Job, error) {
	j := domain.NewJob(jobType, name, payload, maxAttempts)
	return j, s.q.Enqueue(ctx, j)
}

func (s *JobService) Get(ctx context.Context, id string) (*domain.Job, error) {
	return s.q.Get(ctx, id)
}
