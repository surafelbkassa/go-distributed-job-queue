package api

import "github.com/gin-gonic/gin"

func NewRouter(h *Handler) *gin.Engine {
	r := gin.Default()
	r.POST("/jobs", h.Enqueue)
	r.GET("/jobs/:id", h.Get)
	r.GET("/dead", h.Dead)
	r.POST("/dead/:id/requeue", h.Requeue)
	r.GET("/stats", h.Stats)
	return r
}
