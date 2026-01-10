package conversion

import (
	"context"

	"github.com/ffweb/backend/internal/domain"
	"github.com/google/uuid"
)

// Converter определяет интерфейс для конвертации файлов
type Converter interface {
	// Convert выполняет конвертацию файла
	Convert(ctx context.Context, task *domain.Task, progressCallback func(float64)) (outputPath string, err error)
}

// StorageService определяет интерфейс для работы с файловым хранилищем
type StorageService interface {
	// SaveUploadedFile сохраняет загруженный файл
	SaveUploadedFile(ctx context.Context, taskID uuid.UUID, fileName string, data []byte) (string, error)

	// SaveChunk сохраняет чанк файла
	SaveChunk(ctx context.Context, taskID uuid.UUID, chunkNumber int, data []byte) (string, error)

	// MergeChunks объединяет чанки в один файл
	MergeChunks(ctx context.Context, taskID uuid.UUID, totalChunks int, outputFileName string) (string, error)

	// GetFilePath возвращает путь к файлу
	GetFilePath(ctx context.Context, taskID uuid.UUID, fileType string) (string, error)

	// DeleteFile удаляет файл
	DeleteFile(ctx context.Context, filePath string) error
}

// EventBus определяет интерфейс для публикации событий
type EventBus interface {
	// Publish публикует событие прогресса
	Publish(taskID uuid.UUID, event domain.ProgressEvent)

	// Subscribe подписывается на события задачи
	Subscribe(taskID uuid.UUID) <-chan domain.ProgressEvent

	// Unsubscribe отписывается от событий задачи
	Unsubscribe(taskID uuid.UUID, ch <-chan domain.ProgressEvent)
}

