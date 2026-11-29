package repository

import (
	"context"
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	domain "github.com/surafelbkassa/go-distributed-job-queue/internal/domain"
)

const keyPending = "queue:pending"

type RedisQueue struct {
	rdb *redis.Client
}

func NewRedisQueue(rdb *redis.Client) *RedisQueue {
	return &RedisQueue{rdb: rdb}
}

var _ domain.Queue = (*RedisQueue)(nil)

func jobKey(id string) string { return "jobs:" + id }

func (q *RedisQueue) Enqueue(ctx context.Context, j domain.Job, idemKey string) (string, bool, error) {
	idem := ""
	if idemKey != "" {
		idem = "idem:" + idemKey
	}
	res, err := enqueueScript.Run(ctx, q.rdb, []string{keyPending, idem},
		j.ID, j.Type, j.Name, string(j.Payload), j.MaxAttempts).Slice()
	if err != nil {
		return "", false, err
	}
	created := res[0].(int64) == 1
	id, _ := res[1].(string)
	return id, created, nil
}

// func (q *RedisQueue) Dequeue(ctx context.Context, timeout time.Duration) (*domain.Job, error) {
// 	res, err := q.rdb.BRPop(ctx, timeout, "queue:pending").Result()
// 	if errors.Is(err, redis.Nil) {
// 		return nil, nil
// 	}
// 	if err != nil {
// 		return nil, err
// 	}
// 	return q.Get(ctx, res[1])

// }

func (q *RedisQueue) Get(ctx context.Context, id string) (*domain.Job, error) {
	m, err := q.rdb.HGetAll(ctx, jobKey(id)).Result()
	if err != nil {
		return nil, err
	}
	if len(m) == 0 {
		return nil, domain.ErrNotFound
	}
	attempts, _ := strconv.Atoi(m["attempts"])
	maxAttempts, _ := strconv.Atoi(m["max_attempts"])
	created, _ := strconv.ParseInt(m["created_at"], 10, 64)
	return &domain.Job{
		ID: m["id"], Type: m["type"], Payload: []byte(m["payload"]),
		Status: domain.Status(m["status"]), Attempts: attempts,
		MaxAttempts: maxAttempts, LastError: m["last_error"],
		CreatedAt: time.Unix(created, 0),
	}, nil

}
func (q *RedisQueue) Claim(ctx context.Context, lease time.Duration) (*domain.Job, error) {
	id, err := claimScript.Run(ctx, q.rdb, []string{keyPending, keyProcessing}, int(lease.Seconds())).Text()
	if errors.Is(err, redis.Nil) {
		return nil, nil // queue empty, not an error
	}
	if err != nil {
		return nil, err
	}
	return q.Get(ctx, id)
}

func (q *RedisQueue) Ack(ctx context.Context, id string) (bool, error) {
	n, err := ackScript.Run(ctx, q.rdb, []string{keyProcessing}, id).Int()
	return n == 1, err
}

func (q *RedisQueue) Fail(ctx context.Context, id, errMsg string, backoff time.Duration) (domain.Outcome, error) {
	secs := int(math.Ceil(backoff.Seconds()))
	res, err := failScript.Run(ctx, q.rdb,
		[]string{keyProcessing, keyDelayed, keyDead}, id, errMsg, secs).Text()
	return domain.Outcome(res), err
}

func (q *RedisQueue) ReapExpired(ctx context.Context, limit int) ([]string, error) {
	return reapScript.Run(ctx, q.rdb, []string{keyProcessing}, limit).StringSlice()
}

func (q *RedisQueue) PromoteDue(ctx context.Context, limit int) (int, error) {
	return promoteScript.Run(ctx, q.rdb, []string{keyDelayed, keyPending}, limit).Int()
}

func (q *RedisQueue) ListDead(ctx context.Context, limit int) ([]domain.Job, error) {
	ids, err := q.rdb.LRange(ctx, keyDead, 0, int64(limit)-1).Result()
	if err != nil {
		return nil, err
	}
	jobs := make([]domain.Job, 0, len(ids))
	for _, id := range ids {
		if j, err := q.Get(ctx, id); err == nil {
			jobs = append(jobs, *j)
		}
	}
	return jobs, nil
}

func (q *RedisQueue) RequeueDead(ctx context.Context, id string) (bool, error) {
	n, err := requeueScript.Run(ctx, q.rdb, []string{keyDead, keyPending}, id).Int()
	return n == 1, err
}

func (q *RedisQueue) Stats(ctx context.Context) (domain.Stats, error) {
	pipe := q.rdb.Pipeline()
	pending := pipe.LLen(ctx, keyPending)
	processing := pipe.ZCard(ctx, keyProcessing)
	delayed := pipe.ZCard(ctx, keyDelayed)
	dead := pipe.LLen(ctx, keyDead)
	if _, err := pipe.Exec(ctx); err != nil {
		return domain.Stats{}, err
	}
	return domain.Stats{
		Pending:    pending.Val(),
		Processing: processing.Val(),
		Delayed:    delayed.Val(),
		Dead:       dead.Val(),
	}, nil
}
