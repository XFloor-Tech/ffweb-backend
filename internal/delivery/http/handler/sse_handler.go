package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/ffweb/backend/internal/usecase/conversion"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// SSEHandler обрабатывает SSE (Server-Sent Events) запросы
type SSEHandler struct {
	conversionService conversion.Service
	eventBus          conversion.EventBus
}

// NewSSEHandler создает новый экземпляр обработчика SSE
func NewSSEHandler(conversionService conversion.Service, eventBus conversion.EventBus) *SSEHandler {
	return &SSEHandler{
		conversionService: conversionService,
		eventBus:          eventBus,
	}
}

// StreamEvents обрабатывает GET /api/events/:id
// @Summary Stream task events
// @Description Subscribe to Server-Sent Events for real-time task progress updates
// @Tags events
// @Accept json
// @Produce text/event-stream
// @Param id path string true "Task ID" example("550e8400-e29b-41d4-a716-446655440000")
// @Success 200 {string} string "Event stream"
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/events/{id} [get]
func (h *SSEHandler) StreamEvents(c *gin.Context) {
	taskIDStr := c.Param("id")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID задачи"})
		return
	}

	// Проверяем существование задачи
	task, err := h.conversionService.GetTask(c.Request.Context(), taskID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Задача не найдена"})
		return
	}

	// Настраиваем заголовки для SSE
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	// Подписываемся на события
	eventChan := h.eventBus.Subscribe(taskID)
	defer h.eventBus.Unsubscribe(taskID, eventChan)

	// Отправляем текущий статус
	progress, _ := h.conversionService.GetTaskProgress(c.Request.Context(), taskID)
	if progress != nil {
		h.sendSSEEvent(c.Writer, progress)
		c.Writer.Flush()
	}

	// Если задача уже завершена, закрываем соединение
	if task.IsFinished() {
		return
	}

	// Слушаем события
	clientGone := c.Request.Context().Done()
	for {
		select {
		case <-clientGone:
			// Клиент отключился
			return
		case event, ok := <-eventChan:
			if !ok {
				// Канал закрыт
				return
			}

			// Отправляем событие клиенту
			h.sendSSEEvent(c.Writer, &event)
			c.Writer.Flush()

			// Если задача завершена, закрываем соединение
			if event.Status == "completed" || event.Status == "failed" || event.Status == "cancelled" {
				return
			}
		}
	}
}

// sendSSEEvent отправляет SSE событие клиенту
func (h *SSEHandler) sendSSEEvent(w io.Writer, event interface{}) {
	data, _ := json.Marshal(event)
	fmt.Fprintf(w, "data: %s\n\n", data)
}

