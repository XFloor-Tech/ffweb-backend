## Testing Checklist Before Merge

### Environment & Setup
- [ ] FFmpeg is installed and accessible in PATH
- [ ] PostgreSQL is running and accessible
- [ ] Environment variables are properly configured
- [ ] Upload and output directories exist with proper permissions
- [ ] Database migrations are applied successfully
- [ ] Server starts without errors on configured port

### Simple Upload Flow
- [+] POST /api/upload with valid file succeeds
- [+] Returns valid task_id in response
- [+] File is saved to upload directory
- [ ] Task status changes: pending → uploading → processing → completed
- [+] Output file is created in output directory
- [+] GET /api/task/:id returns correct task details
- [ ] Download endpoint returns converted file
- [ ] Cancel task
- [+] healt check

### Chunked Upload Flow
- [ ] POST /api/upload/chunk/initiate creates new task with uploading status
- [ ] Returns task_id and total_chunks
- [ ] POST /api/upload/chunk accepts individual chunks
- [ ] Chunks are stored correctly
- [ ] All chunks can be uploaded (0 to total_chunks-1)
- [ ] POST /api/upload/chunk/complete assembles chunks and starts conversion
- [ ] Conversion completes successfully
- [ ] Final output file is correct

### Task Management
- [ ] GET /api/task/:id returns 404 for non-existent task
- [ ] DELETE /api/task/:id cancels running task
- [ ] Cancelled task cleanup removes temporary files
- [ ] Task status updates correctly throughout lifecycle
- [ ] Progress percentage is accurate (0-100%)

### SSE Events Stream
- [ ] GET /api/events/:id establishes SSE connection
- [ ] Receives progress updates during conversion
- [ ] Connection closes when task completes
- [ ] Handles client disconnection gracefully
- [ ] Returns 404 for non-existent task_id

### Error Handling
- [ ] Invalid file format returns proper error message
- [ ] Missing required fields return 400 Bad Request
- [ ] File size limit enforced (MAX_UPLOAD_SIZE)
- [ ] Chunk upload with invalid task_id fails
- [ ] Duplicate chunk uploads are handled
- [ ] FFmpeg conversion errors are captured and stored
- [ ] Failed tasks have error_message populated

### Edge Cases
- [ ] Empty file upload handled correctly
- [ ] Very large file upload (>1GB) succeeds
- [ ] Concurrent uploads don't interfere with each other
- [ ] Chunk numbers out of range rejected
- [ ] Mismatched total_chunks between initiate and complete rejected
- [ ] Task with already uploaded chunks handled on retry
- [ ] Network interruption during upload handled gracefully

### File Formats & Quality
- [ ] MP4 → MP3 conversion works
- [ ] MP4 → WAV conversion works
- [ ] Different quality settings (low/medium/high) produce different outputs
- [ ] Output files have correct extensions
- [ ] Output files are valid and playable
- [ ] Metadata is preserved or correctly transformed

### Cleanup & Resource Management
- [ ] Temporary chunks are deleted after assembly
- [ ] Failed tasks don't leave orphaned files
- [ ] Cancelled tasks clean up their resources
- [ ] Database records are cleaned up appropriately
- [ ] No memory leaks during long-running conversions
- [ ] File handles are properly closed

### Security & Validation
- [ ] Path traversal attacks are prevented
- [ ] Malicious file names are sanitized
- [ ] File type validation works (not just extension)
- [ ] Input size limits are enforced
- [ ] SQL injection protection verified
- [ ] No sensitive data in error messages

### Performance
- [ ] Simple upload completes in acceptable time
- [ ] Chunked upload completes faster for large files
- [ ] SSE events have minimal latency
- [ ] Database queries are optimized
- [ ] No blocking operations in HTTP handlers
- [ ] Concurrent requests handled without significant degradation

### Integration Tests
- [ ] Full end-to-end test for simple upload
- [ ] Full end-to-end test for chunked upload
- [ ] Test with real FFmpeg conversion
- [ ] Test database persistence and retrieval
- [ ] Test file system operations

---

### Приоритет 1 (Критично)

- [ ] Добавить реальное отслеживание прогресса FFmpeg
- [ ] Реализовать парсинг вывода FFmpeg для получения процента выполнения
- [ ] Добавить валидацию поддерживаемых форматов файлов
- [ ] Добавить проверку наличия FFmpeg при старте

### Приоритет 2 (Важно)

- [ ] Написать unit тесты для use cases
- [ ] Написать integration тесты для API
- [ ] Добавить graceful cleanup временных файлов
- [ ] Реализовать автоматическую очистку старых задач
- [ ] Добавить rate limiting
- [ ] Добавить аутентификацию/авторизацию (если требуется)

### Приоритет 3 (Улучшения)

- [ ] Добавить метрики (Prometheus)
- [ ] Добавить distributed tracing (Jaeger)
- [ ] Реализовать очередь задач (Redis/RabbitMQ)
- [ ] Добавить поддержку S3 для хранения файлов
- [ ] Добавить Docker образ для приложения
- [ ] Настроить CI/CD pipeline
- [ ] Добавить Swagger документацию
- [ ] Реализовать websocket как альтернативу SSE

### Приоритет 4 (Оптимизация)

- [ ] Добавить кэширование (Redis)
- [ ] Оптимизировать работу с большими файлами
- [ ] Добавить пул воркеров для конвертации
- [ ] Реализовать приоритеты задач
- [ ] Добавить ограничение на количество одновременных конвертаций
