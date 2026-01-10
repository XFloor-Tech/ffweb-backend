package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config представляет конфигурацию приложения
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Storage  StorageConfig
	FFmpeg   FFmpegConfig
	App      AppConfig
	Cleanup  CleanupConfig
}

// ServerConfig содержит конфигурацию сервера
type ServerConfig struct {
	Host string
	Port string
}

// DatabaseConfig содержит конфигурацию БД
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// StorageConfig содержит конфигурацию хранилища
type StorageConfig struct {
	UploadDir     string
	OutputDir     string
	MaxUploadSize int64
	ChunkSize     int64
}

// FFmpegConfig содержит конфигурацию FFmpeg
type FFmpegConfig struct {
	Path    string
	Threads int
}

// AppConfig содержит общие настройки приложения
type AppConfig struct {
	Environment string
	LogLevel    string
}

// CleanupConfig содержит настройки очистки старых файлов
type CleanupConfig struct {
	Interval        time.Duration // Интервал запуска очистки
	IncompleteAfter time.Duration // Удалять незавершенные загрузки старше
	CompletedAfter  time.Duration // Удалять завершенные задачи старше
}

// Load загружает конфигурацию из переменных окружения
func Load() (*Config, error) {
	// Загружаем .env файл если он существует
	_ = godotenv.Load()

	cfg := &Config{
		Server: ServerConfig{
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "ffweb"),
			Password: getEnv("DB_PASSWORD", "ffweb_password"),
			DBName:   getEnv("DB_NAME", "ffweb_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Storage: StorageConfig{
			UploadDir:     getEnv("UPLOAD_DIR", "./uploads"),
			OutputDir:     getEnv("OUTPUT_DIR", "./outputs"),
			MaxUploadSize: getEnvInt64("MAX_UPLOAD_SIZE", 2147483648), // 2GB
			ChunkSize:     getEnvInt64("CHUNK_SIZE", 10485760),        // 10MB
		},
		FFmpeg: FFmpegConfig{
			Path:    getEnv("FFMPEG_PATH", "/usr/bin/ffmpeg"),
			Threads: getEnvInt("FFMPEG_THREADS", 4),
		},
		App: AppConfig{
			Environment: getEnv("ENV", "development"),
			LogLevel:    getEnv("LOG_LEVEL", "debug"),
		},
		Cleanup: CleanupConfig{
			Interval:        getEnvDuration("CLEANUP_INTERVAL", time.Hour),                 // 1 час
			IncompleteAfter: getEnvDuration("CLEANUP_INCOMPLETE_AFTER", 24*time.Hour),      // 24 часа
			CompletedAfter:  getEnvDuration("CLEANUP_COMPLETED_AFTER", 7*24*time.Hour),     // 7 дней
		},
	}

	return cfg, nil
}

// GetAddress возвращает полный адрес сервера
func (c *Config) GetAddress() string {
	return fmt.Sprintf("%s:%s", c.Server.Host, c.Server.Port)
}

// getEnv получает переменную окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt получает переменную окружения как int
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvInt64 получает переменную окружения как int64
func getEnvInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvDuration получает переменную окружения как time.Duration
func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
