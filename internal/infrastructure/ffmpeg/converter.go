package ffmpeg

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ffweb/backend/internal/domain"
)

// Converter представляет FFmpeg конвертер
type Converter struct {
	ffmpegPath string
	outputDir  string
}

// NewConverter создает новый экземпляр FFmpeg конвертера
func NewConverter(ffmpegPath, outputDir string) *Converter {
	return &Converter{
		ffmpegPath: ffmpegPath,
		outputDir:  outputDir,
	}
}

// Convert выполняет конвертацию файла с использованием FFmpeg
func (c *Converter) Convert(ctx context.Context, task *domain.Task, progressCallback func(float64)) (string, error) {
	// Формируем имя выходного файла
	outputFileName := c.generateOutputFileName(task.OriginalFileName, task.ConversionFormat.OutputFormat)
	outputPath := filepath.Join(c.outputDir, task.ID.String(), outputFileName)

	// Создаем директорию для выходного файла
	if err := exec.Command("mkdir", "-p", filepath.Dir(outputPath)).Run(); err != nil {
		return "", fmt.Errorf("не удалось создать директорию: %w", err)
	}

	// Формируем команду FFmpeg
	args := c.buildFFmpegArgs(task.OriginalFilePath, outputPath, task.ConversionFormat)

	// Запускаем FFmpeg
	cmd := exec.CommandContext(ctx, c.ffmpegPath, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// TODO: Реализовать отслеживание прогресса через парсинг вывода FFmpeg
	// Для простоты сейчас просто вызываем callback с фиксированными значениями
	go func() {
		progressCallback(25.0)
		progressCallback(50.0)
		progressCallback(75.0)
	}()

	if err := cmd.Run(); err != nil {
		errText := strings.TrimSpace(stderr.String())
		if errText != "" {
			return "", fmt.Errorf("ошибка FFmpeg: %w: %s", err, errText)
		}
		return "", fmt.Errorf("ошибка FFmpeg: %w", err)
	}

	progressCallback(100.0)

	return outputPath, nil
}

// buildFFmpegArgs формирует аргументы для FFmpeg команды
func (c *Converter) buildFFmpegArgs(inputPath, outputPath string, format domain.ConversionFormat) []string {
	args := []string{
		"-i", inputPath,
		"-y", // Перезаписывать существующие файлы
	}

	// Добавляем настройки качества
	switch format.Quality {
	case "high":
		args = append(args, "-q:a", "0", "-q:v", "0")
	case "medium":
		args = append(args, "-q:a", "5", "-q:v", "5")
	case "low":
		args = append(args, "-q:a", "9", "-q:v", "9")
	}

	// Добавляем дополнительные опции
	for key, value := range format.Options {
		if key == "sample_fmt" && !isPCMOutputFormat(format.OutputFormat) {
			continue
		}
		args = append(args, fmt.Sprintf("-%s", key), value)
	}

	// Добавляем выходной файл
	args = append(args, outputPath)

	return args
}

func isPCMOutputFormat(outputFormat string) bool {
	return strings.ToLower(strings.TrimSpace(outputFormat)) == "pcm"
}

// generateOutputFileName генерирует имя выходного файла
func (c *Converter) generateOutputFileName(originalName, format string) string {
	// Убираем расширение из оригинального имени
	name := strings.TrimSuffix(originalName, filepath.Ext(originalName))
	return fmt.Sprintf("%s.%s", name, format)
}
