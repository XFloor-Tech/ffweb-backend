package repository

import (
	"context"

	"github.com/ffweb/backend/internal/domain"
	"github.com/google/uuid"
)

// TaskRepository определяет интерфейс для работы с задачами
type TaskRepository interface {
	// Create создает новую задачу
	Create(ctx context.Context, task *domain.Task) error

	// GetByID получает задачу по ID
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error)

	// Update обновляет задачу
	Update(ctx context.Context, task *domain.Task) error

	// Delete удаляет задачу
	Delete(ctx context.Context, id uuid.UUID) error

	// List получает список задач с пагинацией
	List(ctx context.Context, limit, offset int) ([]*domain.Task, error)

	// UpdateStatus обновляет статус задачи
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.TaskStatus) error

	// UpdateProgress обновляет прогресс задачи
	UpdateProgress(ctx context.Context, id uuid.UUID, progress float64) error
}

