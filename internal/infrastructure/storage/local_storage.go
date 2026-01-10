package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

// LocalStorage представляет локальное файловое хранилище
type LocalStorage struct {
	uploadDir string
	outputDir string
}

// NewLocalStorage создает новый экземпляр локального хранилища
func NewLocalStorage(uploadDir, outputDir string) (*LocalStorage, error) {
	// Создаем директории если их нет
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, fmt.Errorf("не удалось создать директорию загрузок: %w", err)
	}
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("не удалось создать директорию выходных файлов: %w", err)
	}

	return &LocalStorage{
		uploadDir: uploadDir,
		outputDir: outputDir,
	}, nil
}

func (s *LocalStorage) SaveUploadedFile(ctx context.Context, taskID uuid.UUID, fileName string, data []byte) (string, error) {
	// Создаем директорию для задачи
	taskDir := filepath.Join(s.uploadDir, taskID.String())
	if err := os.MkdirAll(taskDir, 0755); err != nil {
		return "", err
	}

	filePath := filepath.Join(taskDir, fileName)
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return "", err
	}

	return filePath, nil
}

func (s *LocalStorage) SaveChunk(ctx context.Context, taskID uuid.UUID, chunkNumber int, data []byte) (string, error) {
	// Создаем директорию для чанков задачи
	chunkDir := filepath.Join(s.uploadDir, taskID.String(), "chunks")
	if err := os.MkdirAll(chunkDir, 0755); err != nil {
		return "", err
	}

	chunkPath := filepath.Join(chunkDir, fmt.Sprintf("chunk_%d", chunkNumber))
	if err := os.WriteFile(chunkPath, data, 0644); err != nil {
		return "", err
	}

	return chunkPath, nil
}

func (s *LocalStorage) MergeChunks(ctx context.Context, taskID uuid.UUID, totalChunks int, outputFileName string) (string, error) {
	taskDir := filepath.Join(s.uploadDir, taskID.String())
	chunkDir := filepath.Join(taskDir, "chunks")
	outputPath := filepath.Join(taskDir, outputFileName)

	// Создаем выходной файл
	outFile, err := os.Create(outputPath)
	if err != nil {
		return "", fmt.Errorf("не удалось создать выходной файл: %w", err)
	}
	defer outFile.Close()

	// Объединяем чанки
	for i := 0; i < totalChunks; i++ {
		chunkPath := filepath.Join(chunkDir, fmt.Sprintf("chunk_%d", i))
		
		chunkData, err := os.ReadFile(chunkPath)
		if err != nil {
			return "", fmt.Errorf("не удалось прочитать чанк %d: %w", i, err)
		}

		if _, err := outFile.Write(chunkData); err != nil {
			return "", fmt.Errorf("не удалось записать чанк %d: %w", i, err)
		}
	}

	// Удаляем директорию с чанками
	os.RemoveAll(chunkDir)

	return outputPath, nil
}

func (s *LocalStorage) GetFilePath(ctx context.Context, taskID uuid.UUID, fileType string) (string, error) {
	var dir string
	switch fileType {
	case "upload":
		dir = s.uploadDir
	case "output":
		dir = s.outputDir
	default:
		return "", fmt.Errorf("неизвестный тип файла: %s", fileType)
	}

	return filepath.Join(dir, taskID.String()), nil
}

func (s *LocalStorage) DeleteFile(ctx context.Context, filePath string) error {
	return os.Remove(filePath)
}

// GetOutputPath возвращает путь для сохранения выходного файла
func (s *LocalStorage) GetOutputPath(taskID uuid.UUID, fileName string) string {
	taskDir := filepath.Join(s.outputDir, taskID.String())
	os.MkdirAll(taskDir, 0755)
	return filepath.Join(taskDir, fileName)
}

// ReadFile читает файл и возвращает его содержимое
func (s *LocalStorage) ReadFile(filePath string) ([]byte, error) {
	return os.ReadFile(filePath)
}

// OpenFile открывает файл для чтения
func (s *LocalStorage) OpenFile(filePath string) (io.ReadCloser, error) {
	return os.Open(filePath)
}

