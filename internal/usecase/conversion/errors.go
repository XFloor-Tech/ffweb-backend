package conversion

import "errors"

var (
	// ErrTaskNotFound возвращается когда задача не найдена
	ErrTaskNotFound = errors.New("задача не найдена")

	// ErrTaskCannotBeCancelled возвращается когда задачу нельзя отменить
	ErrTaskCannotBeCancelled = errors.New("задачу нельзя отменить")

	// ErrInvalidTaskStatus возвращается при некорректном статусе задачи
	ErrInvalidTaskStatus = errors.New("некорректный статус задачи")

	// ErrInvalidFileFormat возвращается при неподдерживаемом формате файла
	ErrInvalidFileFormat = errors.New("неподдерживаемый формат файла")

	// ErrFileTooLarge возвращается когда файл слишком большой
	ErrFileTooLarge = errors.New("файл слишком большой")

	// ErrChunkMismatch возвращается при несоответствии чанков
	ErrChunkMismatch = errors.New("несоответствие чанков")
)

