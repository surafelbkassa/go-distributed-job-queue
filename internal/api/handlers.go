package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/surafelbkassa/go-distributed-job-queue/internal/domain"
	"github.com/surafelbkassa/go-distributed-job-queue/internal/usecase"
)

type Handler struct {
	svc *usecase.JobService
}

func NewHandler(svc *usecase.JobService) *Handler { return &Handler{svc: svc} }

func (h *Handler) Enqueue(c *gin.Context) {
	var req EnqueueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, created, err := h.svc.Enqueue(c.Request.Context(), req.Type, req.Name,
		[]byte(req.Payload), req.MaxAttempts, c.GetHeader("Idempotency-Key"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not enqueue"})
		return
	}
	status := http.StatusCreated
	if !created {
		status = http.StatusOK // same key seen before: same job, nothing new made
	}
	c.JSON(status, gin.H{"id": id, "created": created})
}

func (h *Handler) Get(c *gin.Context) {
	j, err := h.svc.Get(c.Request.Context(), c.Param("id"))
	if errors.Is(err, domain.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, j)
}

func (h *Handler) Dead(c *gin.Context) {
	jobs, err := h.svc.Dead(c.Request.Context(), 100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, jobs)
}

func (h *Handler) Requeue(c *gin.Context) {
	ok, err := h.svc.Requeue(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "not in dead-letter queue"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"requeued": true})
}

func (h *Handler) Stats(c *gin.Context) {
	s, err := h.svc.Stats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, s)
}
