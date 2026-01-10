package upload

import (
	"context"
	"fmt"

	"github.com/ffweb/backend/internal/domain"
	"github.com/ffweb/backend/internal/repository"
	"github.com/ffweb/backend/internal/usecase/conversion"
	"github.com/google/uuid"
)

// Service представляет use case для загрузки файлов
type Service interface {
	// UploadFile загружает файл полностью
	UploadFile(ctx context.Context, fileName string, data []byte, format domain.ConversionFormat) (*domain.Task, error)

	// InitiateChunkedUpload инициирует чанкованную загрузку
	InitiateChunkedUpload(ctx context.Context, fileName string, totalChunks int, format domain.ConversionFormat) (*domain.Task, error)

	// UploadChunk загружает один чанк
	UploadChunk(ctx context.Context, req domain.ChunkUploadRequest, data []byte) error

	// CompleteChunkedUpload завершает чанкованную загрузку
	CompleteChunkedUpload(ctx context.Context, req domain.ChunkCompleteRequest) error
}

type service struct {
	taskRepo     repository.TaskRepository
	chunkRepo    repository.ChunkRepository
	storage      conversion.StorageService
	convService  conversion.Service
	maxFileSize  int64
}

// NewService создает новый экземпляр сервиса загрузки
func NewService(
	taskRepo repository.TaskRepository,
	chunkRepo repository.ChunkRepository,
	storage conversion.StorageService,
	convService conversion.Service,
	maxFileSize int64,
) Service {
	return &service{
		taskRepo:    taskRepo,
		chunkRepo:   chunkRepo,
		storage:     storage,
		convService: convService,
		maxFileSize: maxFileSize,
	}
}

func (s *service) UploadFile(ctx context.Context, fileName string, data []byte, format domain.ConversionFormat) (*domain.Task, error) {
	fileSize := int64(len(data))

	if fileSize > s.maxFileSize {
		return nil, conversion.ErrFileTooLarge
	}

	// Создаем задачу
	task, err := s.convService.CreateTask(ctx, fileName, fileSize, format)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать задачу: %w", err)
	}

	// Сохраняем файл
	filePath, err := s.storage.SaveUploadedFile(ctx, task.ID, fileName, data)
	if err != nil {
		return nil, fmt.Errorf("не удалось сохранить файл: %w", err)
	}

	// Обновляем задачу
	task.OriginalFilePath = filePath
	task.Status = domain.TaskStatusPending
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	// Запускаем конвертацию
	if err := s.convService.StartConversion(ctx, task.ID); err != nil {
		return nil, fmt.Errorf("не удалось запустить конвертацию: %w", err)
	}

	return task, nil
}

func (s *service) InitiateChunkedUpload(ctx context.Context, fileName string, totalChunks int, format domain.ConversionFormat) (*domain.Task, error) {
	task, err := s.convService.CreateTask(ctx, fileName, 0, format)
	if err != nil {
		return nil, err
	}

	task.IsChunked = true
	task.TotalChunks = totalChunks
	task.Status = domain.TaskStatusUploading
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *service) UploadChunk(ctx context.Context, req domain.ChunkUploadRequest, data []byte) error {
	// Проверяем существование задачи
	task, err := s.taskRepo.GetByID(ctx, req.TaskID)
	if err != nil {
		return conversion.ErrTaskNotFound
	}

	if !task.IsChunked {
		return fmt.Errorf("задача не является чанкованной")
	}

	// Сохраняем чанк
	chunkPath, err := s.storage.SaveChunk(ctx, req.TaskID, req.ChunkNumber, data)
	if err != nil {
		return fmt.Errorf("не удалось сохранить чанк: %w", err)
	}

	// Создаем или обновляем запись о чанке
	chunk := &domain.Chunk{
		ID:          uuid.New(),
		TaskID:      req.TaskID,
		ChunkNumber: req.ChunkNumber,
		ChunkSize:   int64(len(data)),
		ChunkPath:   chunkPath,
		ChunkHash:   req.ChunkHash,
		IsUploaded:  true,
	}

	if err := s.chunkRepo.Create(ctx, chunk); err != nil {
		return err
	}

	// Обновляем счетчик загруженных чанков
	uploadedCount, err := s.chunkRepo.CountUploadedChunks(ctx, req.TaskID)
	if err != nil {
		return err
	}

	task.UploadedChunks = uploadedCount
	return s.taskRepo.Update(ctx, task)
}

func (s *service) CompleteChunkedUpload(ctx context.Context, req domain.ChunkCompleteRequest) error {
	task, err := s.taskRepo.GetByID(ctx, req.TaskID)
	if err != nil {
		return conversion.ErrTaskNotFound
	}

	// Проверяем все ли чанки загружены
	uploadedCount, err := s.chunkRepo.CountUploadedChunks(ctx, req.TaskID)
	if err != nil {
		return err
	}

	if uploadedCount != req.TotalChunks {
		return fmt.Errorf("не все чанки загружены: %d из %d", uploadedCount, req.TotalChunks)
	}

	// Объединяем чанки
	filePath, err := s.storage.MergeChunks(ctx, req.TaskID, req.TotalChunks, req.FileName)
	if err != nil {
		return fmt.Errorf("не удалось объединить чанки: %w", err)
	}

	// Обновляем задачу
	task.OriginalFilePath = filePath
	task.Status = domain.TaskStatusPending
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return err
	}

	// Запускаем конвертацию
	return s.convService.StartConversion(ctx, task.ID)
}

