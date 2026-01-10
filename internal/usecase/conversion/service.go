package conversion

import (
	"context"
	"time"

	"github.com/ffweb/backend/internal/domain"
	"github.com/ffweb/backend/internal/repository"
	"github.com/google/uuid"
)

// Service представляет use case для конвертации файлов
type Service interface {
	// CreateTask создает новую задачу конвертации
	CreateTask(ctx context.Context, fileName string, fileSize int64, format domain.ConversionFormat) (*domain.Task, error)

	// GetTask получает информацию о задаче
	GetTask(ctx context.Context, taskID uuid.UUID) (*domain.Task, error)

	// CancelTask отменяет задачу
	CancelTask(ctx context.Context, taskID uuid.UUID) error

	// StartConversion запускает процесс конвертации
	StartConversion(ctx context.Context, taskID uuid.UUID) error

	// GetTaskProgress получает прогресс выполнения задачи
	GetTaskProgress(ctx context.Context, taskID uuid.UUID) (*domain.ProgressEvent, error)
}

type service struct {
	taskRepo   repository.TaskRepository
	chunkRepo  repository.ChunkRepository
	converter  Converter
	storage    StorageService
	eventBus   EventBus
}

// NewService создает новый экземпляр сервиса конвертации
func NewService(
	taskRepo repository.TaskRepository,
	chunkRepo repository.ChunkRepository,
	converter Converter,
	storage StorageService,
	eventBus EventBus,
) Service {
	return &service{
		taskRepo:  taskRepo,
		chunkRepo: chunkRepo,
		converter: converter,
		storage:   storage,
		eventBus:  eventBus,
	}
}

func (s *service) CreateTask(ctx context.Context, fileName string, fileSize int64, format domain.ConversionFormat) (*domain.Task, error) {
	task := &domain.Task{
		ID:               uuid.New(),
		Status:           domain.TaskStatusPending,
		Progress:         0,
		OriginalFileName: fileName,
		OriginalFileSize: fileSize,
		ConversionFormat: format,
	}

	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *service) GetTask(ctx context.Context, taskID uuid.UUID) (*domain.Task, error) {
	return s.taskRepo.GetByID(ctx, taskID)
}

func (s *service) CancelTask(ctx context.Context, taskID uuid.UUID) error {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return err
	}

	if !task.CanBeCancelled() {
		return ErrTaskCannotBeCancelled
	}

	// Устанавливаем статус отмены и время завершения
	now := time.Now()
	task.Status = domain.TaskStatusCancelled
	task.CompletedAt = &now
	return s.taskRepo.Update(ctx, task)
}

func (s *service) StartConversion(ctx context.Context, taskID uuid.UUID) error {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return err
	}

	if task.Status != domain.TaskStatusPending {
		return ErrInvalidTaskStatus
	}

	// Запускаем конвертацию в горутине
	go s.processConversion(context.Background(), task)

	return nil
}

func (s *service) GetTaskProgress(ctx context.Context, taskID uuid.UUID) (*domain.ProgressEvent, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	return &domain.ProgressEvent{
		TaskID:       task.ID,
		Status:       task.Status,
		Progress:     task.Progress,
		ErrorMessage: task.ErrorMessage,
	}, nil
}

func (s *service) processConversion(ctx context.Context, task *domain.Task) {
	// Обновляем статус на "processing"
	_ = s.taskRepo.UpdateStatus(ctx, task.ID, domain.TaskStatusProcessing)

	// Публикуем событие начала обработки
	s.eventBus.Publish(task.ID, domain.ProgressEvent{
		TaskID:   task.ID,
		Status:   domain.TaskStatusProcessing,
		Progress: 0,
		Message:  "Начата конвертация",
	})

	// Выполняем конвертацию
	outputPath, err := s.converter.Convert(ctx, task, func(progress float64) {
		_ = s.taskRepo.UpdateProgress(ctx, task.ID, progress)
		s.eventBus.Publish(task.ID, domain.ProgressEvent{
			TaskID:   task.ID,
			Status:   domain.TaskStatusProcessing,
			Progress: progress,
		})
	})

	if err != nil {
		now := time.Now()
		task.Status = domain.TaskStatusFailed
		task.ErrorMessage = err.Error()
		task.CompletedAt = &now
		_ = s.taskRepo.Update(ctx, task)

		s.eventBus.Publish(task.ID, domain.ProgressEvent{
			TaskID:       task.ID,
			Status:       domain.TaskStatusFailed,
			Progress:     task.Progress,
			ErrorMessage: err.Error(),
		})
		return
	}

	// Обновляем задачу с результатом
	now := time.Now()
	task.Status = domain.TaskStatusCompleted
	task.Progress = 100
	task.OutputFilePath = outputPath
	task.CompletedAt = &now
	_ = s.taskRepo.Update(ctx, task)

	// Публикуем событие завершения
	s.eventBus.Publish(task.ID, domain.ProgressEvent{
		TaskID:   task.ID,
		Status:   domain.TaskStatusCompleted,
		Progress: 100,
		Message:  "Конвертация завершена",
	})
}

