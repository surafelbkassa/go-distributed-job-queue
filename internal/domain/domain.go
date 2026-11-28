package domain

import (
	"time"

	"github.com/google/uuid"
)

func NewJob(jobType, name string, payload []byte, maxAttempts int) Job {
	if maxAttempts <= 0 {
		maxAttempts = 3
	}
	return Job{
		ID:          uuid.New().String(),
		Type:        jobType,
		Name:        name,
		Payload:     payload,
		Status:      StatusPending,
		MaxAttempts: maxAttempts,
		CreatedAt:   time.Now(),
	}
}
