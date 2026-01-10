package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpDelivery "github.com/ffweb/backend/internal/delivery/http"
	"github.com/ffweb/backend/internal/delivery/http/handler"
	"github.com/ffweb/backend/internal/infrastructure/database"
	"github.com/ffweb/backend/internal/infrastructure/eventbus"
	"github.com/ffweb/backend/internal/infrastructure/ffmpeg"
	"github.com/ffweb/backend/internal/infrastructure/storage"
	"github.com/ffweb/backend/internal/usecase/cleanup"
	"github.com/ffweb/backend/internal/usecase/conversion"
	"github.com/ffweb/backend/internal/usecase/upload"
	"github.com/ffweb/backend/pkg/config"
	"github.com/ffweb/backend/pkg/logger"

	_ "github.com/ffweb/backend/docs" // Swagger docs
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           FFWeb Backend API
// @version         1.0
// @description     FFmpeg file conversion API with support for chunked uploads and real-time progress tracking
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Инициализируем логгер
	log := logger.New()
	log.Info("Запуск FFWeb Backend...")

	// Загружаем конфигурацию
	cfg, err := config.Load()
	if err != nil {
		log.Errorf("Не удалось загрузить конфигурацию: %v", err)
		os.Exit(1)
	}
	log.Info("Конфигурация загружена")

	// Подключаемся к БД
	dbConfig := database.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.DBName,
		SSLMode:  cfg.Database.SSLMode,
	}

	db, err := database.NewConnection(dbConfig)
	if err != nil {
		log.Errorf("Не удалось подключиться к БД: %v", err)
		os.Exit(1)
	}
	log.Info("Подключение к БД установлено")

	// Выполняем миграции
	if err := database.RunMigrations(db); err != nil {
		log.Errorf("Не удалось выполнить миграции: %v", err)
		os.Exit(1)
	}
	log.Info("Миграции выполнены")

	// Инициализируем репозитории
	taskRepo := database.NewPostgresTaskRepository(db)
	chunkRepo := database.NewPostgresChunkRepository(db)
	log.Info("Репозитории инициализированы")

	// Инициализируем storage
	localStorage, err := storage.NewLocalStorage(cfg.Storage.UploadDir, cfg.Storage.OutputDir)
	if err != nil {
		log.Errorf("Не удалось инициализировать storage: %v", err)
		os.Exit(1)
	}
	log.Info("Storage инициализирован")

	// Инициализируем event bus
	eventBus := eventbus.NewMemoryEventBus()
	log.Info("Event bus инициализирован")

	// Инициализируем FFmpeg конвертер
	ffmpegConverter := ffmpeg.NewConverter(cfg.FFmpeg.Path, cfg.Storage.OutputDir)
	log.Info("FFmpeg конвертер инициализирован")

	// Инициализируем use cases
	conversionService := conversion.NewService(
		taskRepo,
		chunkRepo,
		ffmpegConverter,
		localStorage,
		eventBus,
	)

	uploadService := upload.NewService(
		taskRepo,
		chunkRepo,
		localStorage,
		conversionService,
		cfg.Storage.MaxUploadSize,
	)
	log.Info("Use cases инициализированы")

	// Инициализируем handlers
	uploadHandler := handler.NewUploadHandler(uploadService, cfg.Storage.MaxUploadSize)
	taskHandler := handler.NewTaskHandler(conversionService)
	sseHandler := handler.NewSSEHandler(conversionService, eventBus)
	downloadHandler := handler.NewDownloadHandler(conversionService, localStorage)
	log.Info("Handlers инициализированы")

	// Инициализируем cleanup сервис
	cleanupService := cleanup.NewService(
		taskRepo,
		chunkRepo,
		cfg.Storage.UploadDir,
		cfg.Storage.OutputDir,
		log,
		cfg.Cleanup.IncompleteAfter,
		cfg.Cleanup.CompletedAfter,
	)

	// Запускаем cleanup worker в фоне
	cleanupCtx, cleanupCancel := context.WithCancel(context.Background())
	defer cleanupCancel()
	
	go cleanupService.StartCleanupWorker(cleanupCtx, cfg.Cleanup.Interval)
	log.Infof("Cleanup worker запущен (интервал: %v, незавершенные: >%v, завершенные: >%v)", 
		cfg.Cleanup.Interval, cfg.Cleanup.IncompleteAfter, cfg.Cleanup.CompletedAfter)

	// Настраиваем роутер
	router := httpDelivery.NewRouter(
		uploadHandler,
		taskHandler,
		sseHandler,
		downloadHandler,
	)

	engine := router.Setup()
	log.Info("Роутер настроен")

	// Swagger route
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Настраиваем HTTP сервер
	srv := &http.Server{
		Addr:    cfg.GetAddress(),
		Handler: engine,
	}

	// Запускаем сервер в горутине
	go func() {
		log.Infof("Сервер запущен на %s", cfg.GetAddress())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Errorf("Ошибка запуска сервера: %v", err)
			os.Exit(1)
		}
	}()

	// Ожидаем сигнал завершения
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Получен сигнал завершения, останавливаем сервер...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Errorf("Ошибка при остановке сервера: %v", err)
	}

	// Останавливаем cleanup worker
	cleanupCancel()
	log.Info("Cleanup worker остановлен")

	// Закрываем event bus
	eventBus.CloseAll()

	log.Info("Сервер остановлен")
}

