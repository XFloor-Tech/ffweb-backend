package domain

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// TaskStatus представляет статус задачи конвертации
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"     // Ожидает обработки
	TaskStatusUploading  TaskStatus = "uploading"   // Идет загрузка
	TaskStatusProcessing TaskStatus = "processing"  // В процессе конвертации
	TaskStatusCompleted  TaskStatus = "completed"   // Завершено успешно
	TaskStatusFailed     TaskStatus = "failed"      // Ошибка
	TaskStatusCancelled  TaskStatus = "cancelled"   // Отменено
)

// ConversionFormat представляет формат конвертации
type ConversionFormat struct {
	OutputFormat string            `json:"output_format"` // mp4, mp3, wav, etc.
	Quality      string            `json:"quality"`       // low, medium, high
	Options      map[string]string `json:"options"`       // Дополнительные опции FFmpeg
}

// Value реализует интерфейс driver.Valuer для сохранения в БД
func (c ConversionFormat) Value() (driver.Value, error) {
	return json.Marshal(c)
}

// Scan реализует интерфейс sql.Scanner для чтения из БД
func (c *ConversionFormat) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("не удалось преобразовать значение в []byte")
	}

	return json.Unmarshal(bytes, c)
}

// Task представляет задачу конвертации
type Task struct {
	ID               uuid.UUID        `json:"id" gorm:"type:uuid;primary_key"`
	Status           TaskStatus       `json:"status" gorm:"type:varchar(20);not null"`
	Progress         float64          `json:"progress" gorm:"type:decimal(5,2);default:0"`
	OriginalFileName string           `json:"original_file_name" gorm:"type:varchar(255);not null"`
	OriginalFileSize int64            `json:"original_file_size" gorm:"type:bigint"`
	OriginalFilePath string           `json:"-" gorm:"type:varchar(500)"`
	OutputFileName   string           `json:"output_file_name,omitempty" gorm:"type:varchar(255)"`
	OutputFilePath   string           `json:"-" gorm:"type:varchar(500)"`
	OutputFileSize   int64            `json:"output_file_size,omitempty" gorm:"type:bigint"`
	ConversionFormat ConversionFormat `json:"conversion_format" gorm:"type:jsonb"`
	ErrorMessage     string           `json:"error_message,omitempty" gorm:"type:text"`
	IsChunked        bool             `json:"is_chunked" gorm:"default:false"`
	TotalChunks      int              `json:"total_chunks,omitempty" gorm:"type:int"`
	UploadedChunks   int              `json:"uploaded_chunks,omitempty" gorm:"type:int"`
	CreatedAt        time.Time        `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt        time.Time        `json:"updated_at" gorm:"autoUpdateTime"`
	CompletedAt      *time.Time       `json:"completed_at,omitempty"`
}

// TableName определяет имя таблицы в БД
func (Task) TableName() string {
	return "tasks"
}

// IsFinished проверяет, завершена ли задача
func (t *Task) IsFinished() bool {
	return t.Status == TaskStatusCompleted ||
		t.Status == TaskStatusFailed ||
		t.Status == TaskStatusCancelled
}

// CanBeCancelled проверяет, можно ли отменить задачу
func (t *Task) CanBeCancelled() bool {
	return t.Status == TaskStatusPending ||
		t.Status == TaskStatusUploading ||
		t.Status == TaskStatusProcessing
}

