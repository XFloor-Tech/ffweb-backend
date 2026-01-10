package handler

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/ffweb/backend/internal/infrastructure/storage"
	"github.com/ffweb/backend/internal/usecase/conversion"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// DownloadHandler обрабатывает запросы скачивания файлов
type DownloadHandler struct {
	conversionService conversion.Service
	storage           *storage.LocalStorage
}

// NewDownloadHandler создает новый экземпляр обработчика скачивания
func NewDownloadHandler(conversionService conversion.Service, storage *storage.LocalStorage) *DownloadHandler {
	return &DownloadHandler{
		conversionService: conversionService,
		storage:           storage,
	}
}

// Download обрабатывает GET /api/download/:id
func (h *DownloadHandler) Download(c *gin.Context) {
	taskIDStr := c.Param("id")
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID задачи"})
		return
	}

	// Получаем задачу
	task, err := h.conversionService.GetTask(c.Request.Context(), taskID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Задача не найдена"})
		return
	}

	// Проверяем что конвертация завершена
	if task.Status != "completed" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Конвертация еще не завершена"})
		return
	}

	// Проверяем что выходной файл существует
	if task.OutputFilePath == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "Файл не найден"})
		return
	}

	// Получаем информацию о файле для определения реального размера
	fileInfo, err := os.Stat(task.OutputFilePath)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Файл не найден"})
		return
	}

	// Открываем файл для чтения
	file, err := h.storage.OpenFile(task.OutputFilePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось открыть файл"})
		return
	}
	defer file.Close()

	// Получаем имя файла
	fileName := filepath.Base(task.OutputFilePath)

	// Устанавливаем заголовки для скачивания
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "application/octet-stream")

	// Отправляем файл с реальным размером из файловой системы
	c.DataFromReader(http.StatusOK, fileInfo.Size(), "application/octet-stream", file, nil)
}

