package http

import (
	"github.com/gin-gonic/gin"
	"github.com/paulomarcusso/internal/http/handlers"
	"github.com/paulomarcusso/internal/storage"
	"github.com/paulomarcusso/internal/worker"
)

func NewRouter(store *storage.InMemoryStore, pool *worker.Pool) *gin.Engine {

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	jobHandler := handlers.NewJobHandler(store, pool)

	r.POST("/jobs", jobHandler.CreateJob)
	r.GET("/jobs/:id", jobHandler.GetJob)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}
