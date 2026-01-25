# API Examples - FFWeb Backend

Примеры запросов к API для тестирования.

## 1. Health Check

```bash
curl http://localhost:8080/health
```

Ответ:
```json
{
  "status": "ok"
}
```

## 2. Обычная загрузка файла

### Запрос
```bash
curl -X POST http://localhost:8080/api/upload \
  -F "file=@./test_video.mp4" \
  -F "output_format=mp3" \
  -F "quality=high"
```

Дополнительно можно передать опции FFmpeg как map:

```bash
curl -X POST http://localhost:8080/api/upload \
  -F "file=@./test_video.mp4" \
  -F "output_format=mp3" \
  -F "quality=high" \
  -F "options[threads]=4" \
  -F "options[b]=192k"
```

### Ответ
```json
{
  "task_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "pending"
}
```

## 3. Чанкованная загрузка (для больших файлов)

### Шаг 1: Инициация
```bash
curl -X POST http://localhost:8080/api/upload/initiate \
  -H "Content-Type: application/json" \
  -d '{
    "file_name": "big_video.mov",
    "total_chunks": 5,
    "output_format": "mp4",
    "quality": "medium",
    "options": {
      "threads": "4",
      "b": "192k"
    }
  }'
```

Ответ:
```json
{
  "task_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "uploading",
  "total_chunks": 5
}
```

### Шаг 2: Загрузка чанков (повторить для каждого чанка)
```bash
# Чанк 0
curl -X POST http://localhost:8080/api/upload/chunk \
  -F "task_id=550e8400-e29b-41d4-a716-446655440000" \
  -F "chunk_number=0" \
  -F "total_chunks=5" \
  -F "chunk=@./chunk_0.bin"

# Чанк 1
curl -X POST http://localhost:8080/api/upload/chunk \
  -F "task_id=550e8400-e29b-41d4-a716-446655440000" \
  -F "chunk_number=1" \
  -F "total_chunks=5" \
  -F "chunk=@./chunk_1.bin"

# ... и так далее для всех чанков
```

Ответ:
```json
{
  "message": "Чанк загружен",
  "chunk_number": 0,
  "total_chunks": 5
}
```

### Шаг 3: Завершение загрузки
```bash
curl -X POST http://localhost:8080/api/upload/complete \
  -H "Content-Type: application/json" \
  -d '{
    "task_id": "550e8400-e29b-41d4-a716-446655440000",
    "total_chunks": 5,
    "file_name": "big_video.mov",
    "output_format": "mp4",
    "quality": "medium"
  }'
```

Примечание: `output_format` и `quality` обязательны по валидации, фактический формат и `options` берутся из шага инициации.

Ответ:
```json
{
  "message": "Загрузка завершена, начата конвертация",
  "task_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

## 4. Получить статус задачи

```bash
curl http://localhost:8080/api/task/550e8400-e29b-41d4-a716-446655440000
```

Ответ:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "processing",
  "progress": 45.5,
  "original_file_name": "video.mp4",
  "original_file_size": 104857600,
  "conversion_format": {
    "output_format": "mp3",
    "quality": "high",
    "options": {}
  },
  "is_chunked": false,
  "created_at": "2026-01-10T12:00:00Z",
  "updated_at": "2026-01-10T12:05:30Z"
}
```

## 5. Подписаться на события прогресса (SSE)

```bash
curl -N http://localhost:8080/api/events/550e8400-e29b-41d4-a716-446655440000
```

Ответ (stream):
```
data: {"task_id":"550e8400-e29b-41d4-a716-446655440000","status":"processing","progress":0,"message":"Начата конвертация"}

data: {"task_id":"550e8400-e29b-41d4-a716-446655440000","status":"processing","progress":25.0}

data: {"task_id":"550e8400-e29b-41d4-a716-446655440000","status":"processing","progress":50.0}

data: {"task_id":"550e8400-e29b-41d4-a716-446655440000","status":"processing","progress":75.0}

data: {"task_id":"550e8400-e29b-41d4-a716-446655440000","status":"completed","progress":100,"message":"Конвертация завершена"}
```

### JavaScript пример для SSE
```javascript
const taskId = "550e8400-e29b-41d4-a716-446655440000";
const eventSource = new EventSource(`http://localhost:8080/api/events/${taskId}`);

eventSource.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log('Progress:', data.progress, '%');
  console.log('Status:', data.status);
  
  if (data.status === 'completed') {
    eventSource.close();
    console.log('Конвертация завершена!');
  }
};

eventSource.onerror = (error) => {
  console.error('SSE Error:', error);
  eventSource.close();
};
```

## 6. Скачать готовый файл

```bash
curl -O -J http://localhost:8080/api/download/550e8400-e29b-41d4-a716-446655440000
```

Это скачает файл с оригинальным именем.

### Альтернатива с wget
```bash
wget --content-disposition http://localhost:8080/api/download/550e8400-e29b-41d4-a716-446655440000
```

## 7. Отменить задачу

```bash
curl -X DELETE http://localhost:8080/api/task/550e8400-e29b-41d4-a716-446655440000
```

Ответ:
```json
{
  "message": "Задача отменена"
}
```

## 8. Комплексный пример: Загрузка и конвертация с отслеживанием

### Bash скрипт
```bash
#!/bin/bash

# 1. Загружаем файл
echo "Загружаем файл..."
RESPONSE=$(curl -s -X POST http://localhost:8080/api/upload \
  -F "file=@./video.mp4" \
  -F "output_format=mp3" \
  -F "quality=high")

# 2. Получаем task_id
TASK_ID=$(echo $RESPONSE | jq -r '.task_id')
echo "Task ID: $TASK_ID"

# 3. Отслеживаем прогресс
echo "Отслеживаем прогресс..."
curl -N "http://localhost:8080/api/events/$TASK_ID" | while read line; do
  if [[ $line == data:* ]]; then
    PROGRESS=$(echo ${line:5} | jq -r '.progress')
    STATUS=$(echo ${line:5} | jq -r '.status')
    echo "[$STATUS] Прогресс: $PROGRESS%"
    
    if [[ "$STATUS" == "completed" ]]; then
      break
    fi
  fi
done

# 4. Скачиваем результат
echo "Скачиваем готовый файл..."
curl -O -J "http://localhost:8080/api/download/$TASK_ID"
echo "Готово!"
```

## 9. Python пример клиента

```python
import requests
import json
import sseclient  # pip install sseclient-py

# 1. Загрузка файла
def upload_file(file_path, output_format='mp4', quality='medium'):
    url = 'http://localhost:8080/api/upload'
    files = {'file': open(file_path, 'rb')}
    data = {
        'output_format': output_format,
        'quality': quality
    }
    
    response = requests.post(url, files=files, data=data)
    return response.json()

# 2. Отслеживание прогресса
def watch_progress(task_id):
    url = f'http://localhost:8080/api/events/{task_id}'
    response = requests.get(url, stream=True)
    client = sseclient.SSEClient(response)
    
    for event in client.events():
        data = json.loads(event.data)
        print(f"[{data['status']}] Progress: {data['progress']}%")
        
        if data['status'] in ['completed', 'failed', 'cancelled']:
            break

# 3. Скачивание файла
def download_file(task_id, output_path):
    url = f'http://localhost:8080/api/download/{task_id}'
    response = requests.get(url)
    
    with open(output_path, 'wb') as f:
        f.write(response.content)

# Использование
if __name__ == '__main__':
    # Загружаем
    result = upload_file('video.mp4', 'mp3', 'high')
    task_id = result['task_id']
    print(f"Task ID: {task_id}")
    
    # Отслеживаем
    watch_progress(task_id)
    
    # Скачиваем
    download_file(task_id, 'output.mp3')
    print("Done!")
```

## 10. Тестирование с Postman

### Коллекция Postman

Создайте новую коллекцию в Postman со следующими запросами:

1. **Health Check**
   - Method: GET
   - URL: `{{base_url}}/health`

2. **Upload File**
   - Method: POST
   - URL: `{{base_url}}/api/upload`
   - Body: form-data
     - file: (file)
     - output_format: mp4
     - quality: high

3. **Get Task Status**
   - Method: GET
   - URL: `{{base_url}}/api/task/{{task_id}}`

4. **Cancel Task**
   - Method: DELETE
   - URL: `{{base_url}}/api/task/{{task_id}}`

5. **Download File**
   - Method: GET
   - URL: `{{base_url}}/api/download/{{task_id}}`

Environment Variables:
- `base_url`: http://localhost:8080
- `task_id`: (set from response)

## Поддерживаемые форматы

Форматы и кодеки определяются установленным FFmpeg и его сборкой. Ниже — популярные примеры.

### Видео форматы
- mp4, mov, avi, mkv, webm, flv, wmv, mpeg

### Аудио форматы
- mp3, wav, flac, aac, ogg, m4a, wma

### Уровни качества
- `low` - низкое качество, быстрая конвертация
- `medium` - среднее качество (по умолчанию)
- `high` - высокое качество, медленная конвертация

