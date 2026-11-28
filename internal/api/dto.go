package api

type EnqueueRequest struct {
	Type        string `json:"type" binding:"required"`
	Name        string `json:"name"`
	Payload     string `json:"payload"`
	MaxAttempts int    `json:"max_attempts"`
}
