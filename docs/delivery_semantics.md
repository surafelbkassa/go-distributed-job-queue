# Delivery semantics

The queue guarantees at-least-once delivery. A job that is claimed and never
acknowledged returns to the queue when its lease expires, so a crash never loses
a job. The cost is that a job can run more than once: if a worker finishes the
work but dies before acking, another worker runs it again.

Exactly-once is not achievable end to end, because the queue cannot know
whether a handler's side effect happened. Instead:
- Enqueue is idempotent. The same Idempotency-Key returns the same job.
- Handlers receive the job ID and must make their effect idempotent, for example
  by passing it to the provider as an idempotency key.

Failure handling:
- Handler error or panic: retry with exponential backoff and jitter.
- Max attempts reached: the job goes to the dead-letter queue with its last error.
- Worker crash: the lease expires, the reaper retries the job.
- Shutdown: workers stop claiming and drain; leases recover anything unfinished.

Chaos test result: N jobs enqueued, N done, 0 lost, X executed more than once.