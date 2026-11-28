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
	j, err := h.svc.Enqueue(c.Request.Context(), req.Type, req.Name, []byte(req.Payload), req.MaxAttempts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not enqueue"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": j.ID, "status": j.Status})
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
