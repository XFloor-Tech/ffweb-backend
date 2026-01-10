package cleanup

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/ffweb/backend/internal/domain"
	"github.com/ffweb/backend/internal/repository"
	"github.com/ffweb/backend/pkg/logger"
	"github.com/google/uuid"
)

// Service представляет сервис для очистки старых файлов
type Service struct {
	taskRepo           repository.TaskRepository
	chunkRepo          repository.ChunkRepository
	uploadDir          string
	outputDir          string
	log                *logger.Logger
	cleanupAfter       time.Duration // Время после которого удаляем незавершенные загрузки
	cleanupCompleted   time.Duration // Время после которого удаляем завершенные задачи
}

// NewService создает новый экземпляр cleanup сервиса
func NewService(
	taskRepo repository.TaskRepository,
	chunkRepo repository.ChunkRepository,
	uploadDir string,
	outputDir string,
	log *logger.Logger,
	cleanupAfter time.Duration,
	cleanupCompleted time.Duration,
) *Service {
	return &Service{
		taskRepo:         taskRepo,
		chunkRepo:        chunkRepo,
		uploadDir:        uploadDir,
		outputDir:        outputDir,
		log:              log,
		cleanupAfter:     cleanupAfter,
		cleanupCompleted: cleanupCompleted,
	}
}

// StartCleanupWorker запускает фоновую задачу очистки
func (s *Service) StartCleanupWorker(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	s.log.Info("Cleanup worker запущен")

	for {
		select {
		case <-ctx.Done():
			s.log.Info("Cleanup worker остановлен")
			return
		case <-ticker.C:
			s.log.Debug("Запуск очистки старых файлов...")
			
			// Очищаем незавершенные загрузки
			if err := s.CleanupOldTasks(ctx); err != nil {
				s.log.Errorf("Ошибка при очистке незавершенных загрузок: %v", err)
			}
			
			// Очищаем старые завершенные задачи
			if err := s.CleanupCompletedTasks(ctx, s.cleanupCompleted); err != nil {
				s.log.Errorf("Ошибка при очистке завершенных задач: %v", err)
			}
			
			// Очищаем осиротевшие файлы (файлы на диске без задач в БД)
			if err := s.CleanupOrphanedFiles(ctx); err != nil {
				s.log.Errorf("Ошибка при очистке осиротевших файлов: %v", err)
			}
		}
	}
}

// CleanupOldTasks удаляет старые незавершенные загрузки
func (s *Service) CleanupOldTasks(ctx context.Context) error {
	cutoffTime := time.Now().Add(-s.cleanupAfter)

	// Находим старые задачи со статусом uploading
	tasks, err := s.taskRepo.List(ctx, 1000, 0) // Получаем до 1000 задач
	if err != nil {
		return err
	}

	cleaned := 0
	for _, task := range tasks {
		// Проверяем только незавершенные загрузки
		if task.Status != domain.TaskStatusUploading {
			continue
		}

		// Проверяем время создания
		if task.CreatedAt.After(cutoffTime) {
			continue
		}

		s.log.Infof("Очистка старой задачи %s (создана %s)", task.ID, task.CreatedAt)

		// Удаляем чанки из БД
		if err := s.chunkRepo.DeleteByTaskID(ctx, task.ID); err != nil {
			s.log.Errorf("Не удалось удалить чанки задачи %s: %v", task.ID, err)
		}

		// Удаляем файлы с диска
		taskDir := filepath.Join(s.uploadDir, task.ID.String())
		if err := os.RemoveAll(taskDir); err != nil {
			s.log.Errorf("Не удалось удалить директорию %s: %v", taskDir, err)
		}

		// Обновляем статус задачи на cancelled или удаляем её
		now := time.Now()
		task.Status = domain.TaskStatusCancelled
		task.ErrorMessage = "Загрузка не была завершена в течение отведенного времени"
		task.CompletedAt = &now
		if err := s.taskRepo.Update(ctx, task); err != nil {
			s.log.Errorf("Не удалось обновить задачу %s: %v", task.ID, err)
		}

		cleaned++
	}

	if cleaned > 0 {
		s.log.Infof("Очищено задач: %d", cleaned)
	}

	return nil
}

// CleanupCompletedTasks удаляет старые завершенные задачи и их файлы
func (s *Service) CleanupCompletedTasks(ctx context.Context, olderThan time.Duration) error {
	cutoffTime := time.Now().Add(-olderThan)

	tasks, err := s.taskRepo.List(ctx, 1000, 0)
	if err != nil {
		return err
	}

	cleaned := 0
	for _, task := range tasks {
		// Проверяем только завершенные задачи
		if !task.IsFinished() {
			continue
		}

		// Проверяем время завершения
		if task.CompletedAt == nil || task.CompletedAt.After(cutoffTime) {
			continue
		}

		s.log.Infof("Очистка завершенной задачи %s (завершена %s)", task.ID, task.CompletedAt)

		// Удаляем файлы
		uploadTaskDir := filepath.Join(s.uploadDir, task.ID.String())
		os.RemoveAll(uploadTaskDir)

		outputTaskDir := filepath.Join(s.outputDir, task.ID.String())
		os.RemoveAll(outputTaskDir)

		// Удаляем чанки из БД
		s.chunkRepo.DeleteByTaskID(ctx, task.ID)

		// Удаляем задачу из БД
		if err := s.taskRepo.Delete(ctx, task.ID); err != nil {
			s.log.Errorf("Не удалось удалить задачу %s: %v", task.ID, err)
		}

		cleaned++
	}

	if cleaned > 0 {
		s.log.Infof("Очищено завершенных задач: %d", cleaned)
	}

	return nil
}

// CleanupOrphanedFiles удаляет файлы, которые есть на диске, но нет в БД
func (s *Service) CleanupOrphanedFiles(ctx context.Context) error {
	s.log.Debug("Поиск осиротевших файлов...")
	
	cleaned := 0
	
	// Очищаем uploads
	uploadCleaned, err := s.cleanupOrphanedInDirectory(ctx, s.uploadDir)
	if err != nil {
		s.log.Errorf("Ошибка при очистке uploads: %v", err)
	} else {
		cleaned += uploadCleaned
	}
	
	// Очищаем outputs
	outputCleaned, err := s.cleanupOrphanedInDirectory(ctx, s.outputDir)
	if err != nil {
		s.log.Errorf("Ошибка при очистке outputs: %v", err)
	} else {
		cleaned += outputCleaned
	}
	
	if cleaned > 0 {
		s.log.Infof("Очищено осиротевших директорий: %d", cleaned)
	}
	
	return nil
}

// cleanupOrphanedInDirectory очищает осиротевшие директории в указанной папке
func (s *Service) cleanupOrphanedInDirectory(ctx context.Context, directory string) (int, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return 0, err
	}
	
	cleaned := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		
		// Проверяем, является ли имя директории UUID задачи
		taskIDStr := entry.Name()
		taskID, err := uuid.Parse(taskIDStr)
		if err != nil {
			// Не UUID, пропускаем
			continue
		}
		
		// Проверяем существование задачи в БД
		_, err = s.taskRepo.GetByID(ctx, taskID)
		if err == nil {
			// Задача существует, не удаляем
			
			continue
		}
		
		// Задача не найдена в БД - удаляем директорию
		dirPath := filepath.Join(directory, taskIDStr)
		s.log.Infof("Удаление осиротевшей директории: %s", dirPath)
		
		if err := os.RemoveAll(dirPath); err != nil {
			s.log.Errorf("Не удалось удалить директорию %s: %v", dirPath, err)
		} else {
			cleaned++
		}
	}
	
	return cleaned, nil
}
