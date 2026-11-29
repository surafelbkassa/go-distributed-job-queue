package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/surafelbkassa/go-distributed-job-queue/internal/domain"
	"github.com/surafelbkassa/go-distributed-job-queue/internal/repository"
)

func newTestQueue(t *testing.T) (*repository.RedisQueue, context.Context) {
	t.Helper()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	// DB 15 is wiped before every test. Never point this at data you care about.
	rdb := redis.NewClient(&redis.Options{Addr: addr, DB: 15})
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Skipf("redis not available: %v", err)
	}
	rdb.FlushDB(ctx)
	return repository.NewRedisQueue(rdb), ctx
}

func TestCrashRecovery(t *testing.T) {
	q, ctx := newTestQueue(t)

	id, created, err := q.Enqueue(ctx, domain.NewJob("email", "t", []byte("{}"), 3), "")
	if err != nil || !created {
		t.Fatalf("enqueue: created=%v err=%v", created, err)
	}

	// Claim with a 1s lease and never ack: this simulates a crashed worker.
	job, err := q.Claim(ctx, time.Second)
	if err != nil || job == nil || job.ID != id || job.Attempts != 1 {
		t.Fatalf("claim: job=%+v err=%v", job, err)
	}

	time.Sleep(2 * time.Second) // the lease expires

	ids, err := q.ReapExpired(ctx, 10)
	if err != nil || len(ids) != 1 || ids[0] != id {
		t.Fatalf("reap: ids=%v err=%v", ids, err)
	}
	out, err := q.Fail(ctx, id, "lease expired", time.Second)
	if err != nil || out != domain.OutcomeRetry {
		t.Fatalf("fail: out=%v err=%v", out, err)
	}

	// A late ack from the "crashed" worker must be rejected.
	if owned, _ := q.Ack(ctx, id); owned {
		t.Fatal("late ack should not succeed")
	}

	time.Sleep(2 * time.Second) // the backoff passes
	if n, err := q.PromoteDue(ctx, 10); err != nil || n != 1 {
		t.Fatalf("promote: n=%d err=%v", n, err)
	}
	again, err := q.Claim(ctx, time.Minute)
	if err != nil || again == nil || again.ID != id || again.Attempts != 2 {
		t.Fatalf("second claim: job=%+v err=%v", again, err)
	}
	if owned, _ := q.Ack(ctx, id); !owned {
		t.Fatal("ack after reclaim should succeed")
	}
}

func TestEnqueueIsIdempotent(t *testing.T) {
	q, ctx := newTestQueue(t)
	id1, c1, err1 := q.Enqueue(ctx, domain.NewJob("email", "t", []byte("{}"), 3), "abc")
	id2, c2, err2 := q.Enqueue(ctx, domain.NewJob("email", "t", []byte("{}"), 3), "abc")
	if err1 != nil || err2 != nil {
		t.Fatalf("errors: %v %v", err1, err2)
	}
	if !c1 || c2 || id1 != id2 {
		t.Fatalf("first created=%v second created=%v ids %s %s", c1, c2, id1, id2)
	}
}

func TestDeadLetterAndRequeue(t *testing.T) {
	q, ctx := newTestQueue(t)
	id, _, err := q.Enqueue(ctx, domain.NewJob("email", "t", []byte("{}"), 1), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.Claim(ctx, time.Minute); err != nil {
		t.Fatal(err)
	}
	out, err := q.Fail(ctx, id, "boom", time.Second)
	if err != nil || out != domain.OutcomeDead {
		t.Fatalf("fail: out=%v err=%v", out, err)
	}
	dead, err := q.ListDead(ctx, 10)
	if err != nil || len(dead) != 1 || dead[0].LastError != "boom" {
		t.Fatalf("dead list: %+v err=%v", dead, err)
	}
	if ok, err := q.RequeueDead(ctx, id); err != nil || !ok {
		t.Fatalf("requeue: ok=%v err=%v", ok, err)
	}
	j, err := q.Get(ctx, id)
	if err != nil || j.Status != domain.StatusPending || j.Attempts != 0 {
		t.Fatalf("after requeue: %+v err=%v", j, err)
	}
}
