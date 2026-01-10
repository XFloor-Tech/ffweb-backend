package domain

import (
	"time"

	"github.com/google/uuid"
)

// Chunk представляет часть загружаемого файла
type Chunk struct {
	ID           uuid.UUID `json:"id" gorm:"type:uuid;primary_key"`
	TaskID       uuid.UUID `json:"task_id" gorm:"type:uuid;not null;index"`
	ChunkNumber  int       `json:"chunk_number" gorm:"type:int;not null"`
	ChunkSize    int64     `json:"chunk_size" gorm:"type:bigint;not null"`
	ChunkPath    string    `json:"-" gorm:"type:varchar(500);not null"`
	ChunkHash    string    `json:"chunk_hash" gorm:"type:varchar(64)"` // MD5 или SHA256 для верификации
	IsUploaded   bool      `json:"is_uploaded" gorm:"default:false"`
	UploadedAt   *time.Time `json:"uploaded_at,omitempty"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
}

// TableName определяет имя таблицы в БД
func (Chunk) TableName() string {
	return "chunks"
}

// ChunkUploadRequest представляет запрос на загрузку чанка
type ChunkUploadRequest struct {
	TaskID      uuid.UUID `json:"task_id" binding:"required"`
	ChunkNumber int       `json:"chunk_number" binding:"required,min=0"`
	TotalChunks int       `json:"total_chunks" binding:"required,min=1"`
	ChunkHash   string    `json:"chunk_hash"`
}

// ChunkCompleteRequest представляет запрос на завершение чанкованной загрузки
type ChunkCompleteRequest struct {
	TaskID      uuid.UUID `json:"task_id" binding:"required"`
	TotalChunks int       `json:"total_chunks" binding:"required,min=1"`
	FileName    string    `json:"file_name" binding:"required"`
}

