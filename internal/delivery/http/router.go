package http

import (
	"github.com/ffweb/backend/internal/delivery/http/handler"
	"github.com/ffweb/backend/internal/delivery/http/middleware"
	"github.com/gin-gonic/gin"
)

// Router настраивает маршруты приложения
type Router struct {
	uploadHandler   *handler.UploadHandler
	taskHandler     *handler.TaskHandler
	sseHandler      *handler.SSEHandler
	downloadHandler *handler.DownloadHandler
}

// NewRouter создает новый экземпляр роутера
func NewRouter(
	uploadHandler *handler.UploadHandler,
	taskHandler *handler.TaskHandler,
	sseHandler *handler.SSEHandler,
	downloadHandler *handler.DownloadHandler,
) *Router {
	return &Router{
		uploadHandler:   uploadHandler,
		taskHandler:     taskHandler,
		sseHandler:      sseHandler,
		downloadHandler: downloadHandler,
	}
}

// Setup настраивает все маршруты
func (r *Router) Setup() *gin.Engine {
	router := gin.Default()

	// Применяем middleware
	router.Use(middleware.CORS())
	router.Use(middleware.ErrorHandler())

	// Health check
	// @Summary Health check
	// @Description Check if the API is running
	// @Tags health
	// @Accept json
	// @Produce json
	// @Success 200 {object} map[string]string
	// @Router /health [get]
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API группа
	api := router.Group("/api")
	{
		// Upload endpoints
		api.POST("/upload", r.uploadHandler.Upload)
		api.POST("/upload/chunk/initiate", r.uploadHandler.InitiateChunkedUpload)
		api.POST("/upload/chunk", r.uploadHandler.UploadChunk)
		api.POST("/upload/chunk/complete", r.uploadHandler.CompleteUpload)

		// Task endpoints
		api.GET("/task/:id", r.taskHandler.GetTask)
		api.DELETE("/task/:id", r.taskHandler.CancelTask)

		// SSE endpoint
		api.GET("/events/:id", r.sseHandler.StreamEvents)

		// Download endpoint
		api.GET("/download/:id", r.downloadHandler.Download)
	}

	return router
}
