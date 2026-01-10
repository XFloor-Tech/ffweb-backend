package eventbus

import (
	"sync"

	"github.com/ffweb/backend/internal/domain"
	"github.com/google/uuid"
)

// MemoryEventBus представляет in-memory шину событий для SSE
type MemoryEventBus struct {
	mu          sync.RWMutex
	subscribers map[uuid.UUID][]chan domain.ProgressEvent
}

// NewMemoryEventBus создает новый экземпляр in-memory event bus
func NewMemoryEventBus() *MemoryEventBus {
	return &MemoryEventBus{
		subscribers: make(map[uuid.UUID][]chan domain.ProgressEvent),
	}
}

// Publish публикует событие для всех подписчиков задачи
func (e *MemoryEventBus) Publish(taskID uuid.UUID, event domain.ProgressEvent) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if channels, ok := e.subscribers[taskID]; ok {
		for _, ch := range channels {
			// Неблокирующая отправка
			select {
			case ch <- event:
			default:
				// Канал заполнен, пропускаем
			}
		}
	}
}

// Subscribe подписывается на события задачи
func (e *MemoryEventBus) Subscribe(taskID uuid.UUID) <-chan domain.ProgressEvent {
	e.mu.Lock()
	defer e.mu.Unlock()

	ch := make(chan domain.ProgressEvent, 10)
	e.subscribers[taskID] = append(e.subscribers[taskID], ch)
	return ch
}

// Unsubscribe отписывается от событий задачи
func (e *MemoryEventBus) Unsubscribe(taskID uuid.UUID, ch <-chan domain.ProgressEvent) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if channels, ok := e.subscribers[taskID]; ok {
		for i, subscriber := range channels {
			if subscriber == ch {
				// Удаляем канал из списка
				e.subscribers[taskID] = append(channels[:i], channels[i+1:]...)
				close(subscriber)
				break
			}
		}

		// Если больше нет подписчиков, удаляем задачу из карты
		if len(e.subscribers[taskID]) == 0 {
			delete(e.subscribers, taskID)
		}
	}
}

// CloseAll закрывает все каналы и очищает подписчиков
func (e *MemoryEventBus) CloseAll() {
	e.mu.Lock()
	defer e.mu.Unlock()

	for _, channels := range e.subscribers {
		for _, ch := range channels {
			close(ch)
		}
	}
	e.subscribers = make(map[uuid.UUID][]chan domain.ProgressEvent)
}

