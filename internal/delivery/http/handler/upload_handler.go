package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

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

// UploadResponse represents the response for upload
// @Description Response after successful file upload
type UploadResponse struct {
	TaskID string `json:"task_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Status string `json:"status" example:"processing"`
}

// ErrorResponse represents an error response
// @Description Error response message
type ErrorResponse struct {
	Error string `json:"error" example:"Файл не найден"`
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
	OutputFormat string `form:"output_format" binding:"required"`
	Quality      string `form:"quality" binding:"required,oneof=low medium high"`
	// Options is a JSON-encoded string (e.g. {"threads":"4","b":"192k"}).
	// For backward compatibility, legacy multipart keys like options[threads]=4 are also supported.
	Options string `form:"options"`
}

func parseUploadOptionsFromMultipart(c *gin.Context) (map[string]string, error) {
	// c.FormFile(...) already triggers multipart parsing in Gin, but be defensive.
	if c.Request.MultipartForm == nil {
		_ = c.Request.ParseMultipartForm(32 << 20)
	}
	if c.Request.MultipartForm == nil {
		return nil, nil
	}

	// Preferred format: a single "options" field containing JSON object.
	if vals := c.Request.MultipartForm.Value["options"]; len(vals) > 0 {
		raw := strings.TrimSpace(vals[0])
		if raw != "" {
			var rawMap map[string]interface{}
			if err := json.Unmarshal([]byte(raw), &rawMap); err != nil {
				return nil, fmt.Errorf("invalid options json: %w", err)
			}
			m := make(map[string]string, len(rawMap))
			for key, val := range rawMap {
				switch v := val.(type) {
				case string:
					m[key] = v
				case float64, bool, int, int64, uint64:
					m[key] = fmt.Sprint(v)
				case nil:
					continue
				default:
					return nil, fmt.Errorf("invalid options value for %q", key)
				}
			}
			if len(m) == 0 {
				return nil, nil
			}
			return m, nil
		}
	}

	// Backward compatible format: options[key]=value form fields.
	m := make(map[string]string)
	for k, vals := range c.Request.MultipartForm.Value {
		if !strings.HasPrefix(k, "options[") || !strings.HasSuffix(k, "]") {
			continue
		}
		key := strings.TrimSuffix(strings.TrimPrefix(k, "options["), "]")
		if key == "" || len(vals) == 0 {
			continue
		}
		m[key] = vals[0]
	}
	if len(m) == 0 {
		return nil, nil
	}
	return m, nil
}

// Upload обрабатывает POST /api/upload
// @Summary Upload file for conversion
// @Description Upload a single file for conversion with specified format and quality
// @Tags upload
// @Accept multipart/form-data
// @Param file formData file true "File to upload"
// @Param output_format formData string true "Output format (e.g., mp4, webm, avi)" example(mp4)
// @Param quality formData string true "Quality (low, medium, high)" Enums(low, medium, high) example(medium)
// @Param options formData string false "Additional conversion options as JSON object string" example("{\"threads\":\"4\",\"b\":\"192k\"}")
// @Produce json
// @Success 201 {object} UploadResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/upload [post]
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

	options, err := parseUploadOptionsFromMultipart(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные параметры options"})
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
		Options:      options,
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
	TaskID      string `form:"task_id" binding:"required" example:"550e8400-e29b-41d4-a716-446655440000"`
	ChunkNumber int    `form:"chunk_number" binding:"required,min=0" example:0`
	TotalChunks int    `form:"total_chunks" binding:"required,min=1" example:5`
	ChunkHash   string `form:"chunk_hash" example:"5d41402abc4b2a76b9719d911017c592"`
}

// UploadChunkResponse represents the response for uploading a chunk
type UploadChunkResponse struct {
	Message     string `json:"message" example:"Чанк загружен"`
	ChunkNumber int    `json:"chunk_number" example:0`
	TotalChunks int    `json:"total_chunks" example:5`
}

// UploadChunk обрабатывает POST /api/upload/chunk
// @Summary Upload a file chunk
// @Description Upload a single chunk of a file during chunked upload process
// @Tags upload
// @Accept multipart/form-data
// @Param task_id formData string true "Task ID from initiate response" example:"550e8400-e29b-41d4-a716-446655440000"
// @Param chunk_number formData int true "Chunk number (0-based)" example:0
// @Param total_chunks formData int true "Total number of chunks" example:5
// @Param chunk_hash formData string false "MD5 hash of the chunk for verification" example:"5d41402abc4b2a76b9719d911017c592"
// @Param chunk formData file true "Chunk data"
// @Produce json
// @Success 200 {object} UploadChunkResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/upload/chunk [post]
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
		"message":      "Чанк загружен",
		"chunk_number": req.ChunkNumber,
		"total_chunks": req.TotalChunks,
	})
}

// CompleteUploadRequest представляет запрос на завершение загрузки
type CompleteUploadRequest struct {
	TaskID       string `json:"task_id" binding:"required" example:"550e8400-e29b-41d4-a716-446655440000"`
	TotalChunks  int    `json:"total_chunks" binding:"required,min=1" example:5`
	FileName     string `json:"file_name" binding:"required" example:"video.mov"`
	OutputFormat string `json:"output_format" binding:"required" example:"mp4"`
	Quality      string `json:"quality" binding:"required,oneof=low medium high" example:"medium"`
}

// CompleteUploadResponse represents the response for completing upload
type CompleteUploadResponse struct {
	Message string `json:"message" example:"Загрузка завершена, начата конвертация"`
	TaskID  string `json:"task_id" example:"550e8400-e29b-41d4-a716-446655440000"`
}

// CompleteUpload обрабатывает POST /api/upload/chunk/complete
// @Summary Complete chunked upload
// @Description Complete a chunked upload and start the conversion process
// @Tags upload
// @Accept json
// @Param request body CompleteUploadRequest true "Complete upload request"
// @Produce json
// @Success 200 {object} CompleteUploadResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/upload/chunk/complete [post]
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
	FileName     string            `json:"file_name" binding:"required" example:"video.mov"`
	TotalChunks  int               `json:"total_chunks" binding:"required,min=1" example:5`
	OutputFormat string            `json:"output_format" binding:"required" example:"mp4"`
	Quality      string            `json:"quality" binding:"required,oneof=low medium high" example:"medium"`
	Options      map[string]string `json:"options"`
}

// InitiateChunkedUploadResponse represents the response for initiating chunked upload
type InitiateChunkedUploadResponse struct {
	TaskID      string `json:"task_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Status      string `json:"status" example:"uploading"`
	TotalChunks int    `json:"total_chunks" example:5`
}

// InitiateChunkedUpload обрабатывает POST /api/upload/chunk/initiate
// @Summary Initiate chunked upload
// @Description Initialize a chunked file upload session for large files
// @Tags upload
// @Accept json
// @Param request body InitiateChunkedUploadRequest true "Chunked upload initiation request"
// @Produce json
// @Success 201 {object} InitiateChunkedUploadResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/upload/chunk/initiate [post]
func (h *UploadHandler) InitiateChunkedUpload(c *gin.Context) {
	var req InitiateChunkedUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные параметры"})
		return
	}

	format := domain.ConversionFormat{
		OutputFormat: req.OutputFormat,
		Quality:      req.Quality,
		Options:      req.Options,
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
