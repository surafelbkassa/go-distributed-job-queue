package usecase_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/surafelbkassa/go-distributed-job-queue/internal/domain"
	"github.com/surafelbkassa/go-distributed-job-queue/internal/usecase"
)

type fakeQueue struct {
	domain.Queue // embedded so the test only implements what it needs
	job          *domain.Job
	acked        []string
	failed       []string
}

func (f *fakeQueue) Claim(ctx context.Context, lease time.Duration) (*domain.Job, error) {
	j := f.job
	f.job = nil
	return j, nil
}

func (f *fakeQueue) Ack(ctx context.Context, id string) (bool, error) {
	f.acked = append(f.acked, id)
	return true, nil
}

func (f *fakeQueue) Fail(ctx context.Context, id, msg string, b time.Duration) (domain.Outcome, error) {
	f.failed = append(f.failed, id)
	return domain.OutcomeRetry, nil
}

func runWith(t *testing.T, h usecase.HandlerFunc) *fakeQueue {
	t.Helper()
	q := &fakeQueue{job: &domain.Job{ID: "j1", Type: "x", Attempts: 1}}
	reg := usecase.NewRegistry()
	reg.Register("x", h)
	cfg := usecase.ProcessorConfig{
		Lease: time.Minute, JobTimeout: time.Second,
		BackoffBase: time.Millisecond, BackoffMax: time.Second,
	}
	p := usecase.NewProcessor(q, reg, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ran, err := p.RunOne(context.Background())
	if err != nil || !ran {
		t.Fatalf("RunOne: ran=%v err=%v", ran, err)
	}
	return q
}

func TestSuccessAcks(t *testing.T) {
	q := runWith(t, func(ctx context.Context, j *domain.Job) error { return nil })
	if len(q.acked) != 1 || len(q.failed) != 0 {
		t.Fatalf("acked=%v failed=%v", q.acked, q.failed)
	}
}

func TestErrorFails(t *testing.T) {
	q := runWith(t, func(ctx context.Context, j *domain.Job) error { return context.DeadlineExceeded })
	if len(q.failed) != 1 || len(q.acked) != 0 {
		t.Fatalf("acked=%v failed=%v", q.acked, q.failed)
	}
}

func TestPanicFailsInsteadOfCrashing(t *testing.T) {
	q := runWith(t, func(ctx context.Context, j *domain.Job) error { panic("boom") })
	if len(q.failed) != 1 || len(q.acked) != 0 {
		t.Fatalf("acked=%v failed=%v", q.acked, q.failed)
	}
}

func TestBackoffStaysInBounds(t *testing.T) {
	for attempt := 1; attempt <= 12; attempt++ {
		d := usecase.Backoff(attempt, time.Second, 30*time.Second)
		if d <= 0 || d > 30*time.Second {
			t.Fatalf("attempt %d: backoff %v out of bounds", attempt, d)
		}
	}
}
