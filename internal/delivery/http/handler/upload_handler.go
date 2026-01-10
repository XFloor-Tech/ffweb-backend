package handler

import (
	"net/http"

	"github.com/ffweb/backend/internal/domain"
	"github.com/ffweb/backend/internal/usecase/upload"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// UploadHandler обрабатывает запросы загрузки файлов
type UploadHandler struct {
	uploadService upload.Service
	maxFileSize   int64
}

// NewUploadHandler создает новый экземпляр обработчика загрузки
func NewUploadHandler(uploadService upload.Service, maxFileSize int64) *UploadHandler {
	return &UploadHandler{
		uploadService: uploadService,
		maxFileSize:   maxFileSize,
	}
}

// UploadRequest представляет запрос на загрузку файла
type UploadRequest struct {
	OutputFormat string            `form:"output_format" binding:"required"`
	Quality      string            `form:"quality" binding:"required,oneof=low medium high"`
	Options      map[string]string `form:"options"`
}

// Upload обрабатывает POST /api/upload
func (h *UploadHandler) Upload(c *gin.Context) {
	// Получаем файл из формы
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Файл не найден"})
		return
	}

	// Проверяем размер файла
	if file.Size > h.maxFileSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Файл слишком большой"})
		return
	}

	// Парсим параметры конвертации
	var req UploadRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные параметры"})
		return
	}

	// Читаем содержимое файла
	fileData, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось прочитать файл"})
		return
	}
	defer fileData.Close()

	data := make([]byte, file.Size)
	if _, err := fileData.Read(data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось прочитать данные файла"})
		return
	}

	// Создаем формат конвертации
	format := domain.ConversionFormat{
		OutputFormat: req.OutputFormat,
		Quality:      req.Quality,
		Options:      req.Options,
	}

	// Загружаем файл
	task, err := h.uploadService.UploadFile(c.Request.Context(), file.Filename, data, format)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"task_id": task.ID,
		"status":  task.Status,
	})
}

// UploadChunkRequest представляет запрос на загрузку чанка
type UploadChunkRequest struct {
	TaskID      string `form:"task_id" binding:"required"`
	ChunkNumber int    `form:"chunk_number" binding:"required,min=0"`
	TotalChunks int    `form:"total_chunks" binding:"required,min=1"`
	ChunkHash   string `form:"chunk_hash"`
}

// UploadChunk обрабатывает POST /api/upload/chunk
func (h *UploadHandler) UploadChunk(c *gin.Context) {
	var req UploadChunkRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные параметры"})
		return
	}

	// Парсим task_id
	taskID, err := uuid.Parse(req.TaskID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный task_id"})
		return
	}

	// Получаем чанк из формы
	file, err := c.FormFile("chunk")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Чанк не найден"})
		return
	}

	// Читаем содержимое чанка
	fileData, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось прочитать чанк"})
		return
	}
	defer fileData.Close()

	data := make([]byte, file.Size)
	if _, err := fileData.Read(data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось прочитать данные чанка"})
		return
	}

	// Загружаем чанк
	chunkReq := domain.ChunkUploadRequest{
		TaskID:      taskID,
		ChunkNumber: req.ChunkNumber,
		TotalChunks: req.TotalChunks,
		ChunkHash:   req.ChunkHash,
	}

	if err := h.uploadService.UploadChunk(c.Request.Context(), chunkReq, data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":        "Чанк загружен",
		"chunk_number":   req.ChunkNumber,
		"total_chunks":   req.TotalChunks,
	})
}

// CompleteUploadRequest представляет запрос на завершение загрузки
type CompleteUploadRequest struct {
	TaskID      string `json:"task_id" binding:"required"`
	TotalChunks int    `json:"total_chunks" binding:"required,min=1"`
	FileName    string `json:"file_name" binding:"required"`
	OutputFormat string `json:"output_format" binding:"required"`
	Quality      string `json:"quality" binding:"required,oneof=low medium high"`
}

// CompleteUpload обрабатывает POST /api/upload/complete
func (h *UploadHandler) CompleteUpload(c *gin.Context) {
	var req CompleteUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные параметры"})
		return
	}

	// Парсим task_id
	taskID, err := uuid.Parse(req.TaskID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный task_id"})
		return
	}

	// Завершаем загрузку
	completeReq := domain.ChunkCompleteRequest{
		TaskID:      taskID,
		TotalChunks: req.TotalChunks,
		FileName:    req.FileName,
	}

	if err := h.uploadService.CompleteChunkedUpload(c.Request.Context(), completeReq); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Загрузка завершена, начата конвертация",
		"task_id": taskID,
	})
}

// InitiateChunkedUploadRequest представляет запрос на инициацию чанкованной загрузки
type InitiateChunkedUploadRequest struct {
	FileName     string `json:"file_name" binding:"required"`
	TotalChunks  int    `json:"total_chunks" binding:"required,min=1"`
	OutputFormat string `json:"output_format" binding:"required"`
	Quality      string `json:"quality" binding:"required,oneof=low medium high"`
}

// InitiateChunkedUpload обрабатывает POST /api/upload/initiate
func (h *UploadHandler) InitiateChunkedUpload(c *gin.Context) {
	var req InitiateChunkedUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные параметры"})
		return
	}

	format := domain.ConversionFormat{
		OutputFormat: req.OutputFormat,
		Quality:      req.Quality,
	}

	task, err := h.uploadService.InitiateChunkedUpload(c.Request.Context(), req.FileName, req.TotalChunks, format)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"task_id":      task.ID,
		"status":       task.Status,
		"total_chunks": task.TotalChunks,
	})
}

