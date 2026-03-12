package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/paulomarcusso/internal/domain"
	"github.com/paulomarcusso/internal/storage"
	"github.com/paulomarcusso/internal/worker"
)

type JobHandler struct {
	store *storage.InMemoryStore
	pool  *worker.Pool
}

func NewJobHandler(store *storage.InMemoryStore, pool *worker.Pool) *JobHandler {
	return &JobHandler{
		store: store,
		pool:  pool,
	}
}

type createJobRequest struct {
	Type    domain.JobType `json:"type" binding:"required"`
	Payload string         `json:"payload" binding:"required"`
}

func (h *JobHandler) CreateJob(c *gin.Context) {

	var req createJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request",
		})
		return
	}

	if req.Type != domain.JobTypeReport {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "unsupported job type",
		})
		return
	}

	job := h.store.CreateJob(domain.JobTypeReport, req.Payload)
	h.pool.Enqueue(job)

	c.JSON(http.StatusAccepted, job)

}

func (h *JobHandler) GetJob(c *gin.Context) {

	id := c.Param("id")
	job, ok := h.store.GetJob(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "job not found.",
		})
		return
	}

	c.JSON(http.StatusOK, job)

}
