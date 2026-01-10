package database

import (
	"context"

	"github.com/ffweb/backend/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresChunkRepository struct {
	db *gorm.DB
}

// NewPostgresChunkRepository создает новый экземпляр PostgreSQL репозитория для чанков
func NewPostgresChunkRepository(db *gorm.DB) *postgresChunkRepository {
	return &postgresChunkRepository{db: db}
}

func (r *postgresChunkRepository) Create(ctx context.Context, chunk *domain.Chunk) error {
	return r.db.WithContext(ctx).Create(chunk).Error
}

func (r *postgresChunkRepository) GetByTaskID(ctx context.Context, taskID uuid.UUID) ([]*domain.Chunk, error) {
	var chunks []*domain.Chunk
	if err := r.db.WithContext(ctx).
		Where("task_id = ?", taskID).
		Order("chunk_number ASC").
		Find(&chunks).Error; err != nil {
		return nil, err
	}
	return chunks, nil
}

func (r *postgresChunkRepository) GetByTaskIDAndNumber(ctx context.Context, taskID uuid.UUID, chunkNumber int) (*domain.Chunk, error) {
	var chunk domain.Chunk
	if err := r.db.WithContext(ctx).
		Where("task_id = ? AND chunk_number = ?", taskID, chunkNumber).
		First(&chunk).Error; err != nil {
		return nil, err
	}
	return &chunk, nil
}

func (r *postgresChunkRepository) Update(ctx context.Context, chunk *domain.Chunk) error {
	return r.db.WithContext(ctx).Save(chunk).Error
}

func (r *postgresChunkRepository) DeleteByTaskID(ctx context.Context, taskID uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&domain.Chunk{}, "task_id = ?", taskID).Error
}

func (r *postgresChunkRepository) CountUploadedChunks(ctx context.Context, taskID uuid.UUID) (int, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&domain.Chunk{}).
		Where("task_id = ? AND is_uploaded = ?", taskID, true).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}

