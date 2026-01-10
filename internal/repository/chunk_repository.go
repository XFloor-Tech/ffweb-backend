package repository

import (
	"context"

	"github.com/ffweb/backend/internal/domain"
	"github.com/google/uuid"
)

// ChunkRepository определяет интерфейс для работы с чанками
type ChunkRepository interface {
	// Create создает новый чанк
	Create(ctx context.Context, chunk *domain.Chunk) error

	// GetByTaskID получает все чанки для задачи
	GetByTaskID(ctx context.Context, taskID uuid.UUID) ([]*domain.Chunk, error)

	// GetByTaskIDAndNumber получает конкретный чанк задачи
	GetByTaskIDAndNumber(ctx context.Context, taskID uuid.UUID, chunkNumber int) (*domain.Chunk, error)

	// Update обновляет чанк
	Update(ctx context.Context, chunk *domain.Chunk) error

	// DeleteByTaskID удаляет все чанки задачи
	DeleteByTaskID(ctx context.Context, taskID uuid.UUID) error

	// CountUploadedChunks подсчитывает загруженные чанки
	CountUploadedChunks(ctx context.Context, taskID uuid.UUID) (int, error)
}

