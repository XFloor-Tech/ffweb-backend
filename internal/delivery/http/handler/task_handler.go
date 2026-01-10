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

// GetTask обрабатывает GET /api/task/:id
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

