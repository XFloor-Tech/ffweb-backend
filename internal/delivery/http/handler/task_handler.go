package handler

import (
	"net/http"

	"github.com/ffweb/backend/internal/usecase/conversion"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TaskHandler обрабатывает запросы для работы с задачами
type TaskHandler struct {
	conversionService conversion.Service
}

// NewTaskHandler создает новый экземпляр обработчика задач
func NewTaskHandler(conversionService conversion.Service) *TaskHandler {
	return &TaskHandler{
		conversionService: conversionService,
	}
}

// Task represents a conversion task
// @Description Conversion task information
type Task struct {
	ID             string `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Status         string `json:"status" example:"processing"`
	InputFilePath  string `json:"input_file_path" example:"/uploads/video.mov"`
	OutputFilePath string `json:"output_file_path" example:"/outputs/video.mp4"`
	Progress       int    `json:"progress" example:50`
	Error          string `json:"error,omitempty" example:""`
	CreatedAt      string `json:"created_at" example:"2024-01-10T12:00:00Z"`
	UpdatedAt      string `json:"updated_at" example:"2024-01-10T12:05:00Z"`
}

// CancelTaskResponse represents the response for cancelling a task
type CancelTaskResponse struct {
	Message string `json:"message" example:"Задача отменена"`
}

// GetTask обрабатывает GET /api/task/:id
// @Summary Get task status
// @Description Get the current status and progress of a conversion task
// @Tags task
// @Accept json
// @Produce json
// @Param id path string true "Task ID" example("550e8400-e29b-41d4-a716-446655440000")
// @Success 200 {object} Task
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/task/{id} [get]
func (h *TaskHandler) GetTask(c *gin.Context) {
	taskIDStr := c.Param("id")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID задачи"})
		return
	}

	task, err := h.conversionService.GetTask(c.Request.Context(), taskID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Задача не найдена"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// CancelTask обрабатывает DELETE /api/task/:id
// @Summary Cancel a task
// @Description Cancel a running or pending conversion task
// @Tags task
// @Accept json
// @Produce json
// @Param id path string true "Task ID" example("550e8400-e29b-41d4-a716-446655440000")
// @Success 200 {object} CancelTaskResponse
// @Failure 400 {object} ErrorResponse
// @Router /api/task/{id} [delete]
func (h *TaskHandler) CancelTask(c *gin.Context) {
	taskIDStr := c.Param("id")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID задачи"})
		return
	}

	if err := h.conversionService.CancelTask(c.Request.Context(), taskID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Задача отменена"})
}

