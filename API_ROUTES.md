# API Routes - Список всех эндпоинтов

## 📋 Обзор эндпоинтов

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/api/peers` | Получить все пиры |
| POST | `/api/peer` | Добавить один пир |
| POST | `/api/peers` | Добавить несколько пиров |
| DELETE | `/api/peers/:host/:port` | Удалить пир |
| GET | `/health` | Health check |

---

## 1. GET /api/peers

**Описание:** Получить список всех пиров из базы данных

**Ответ:**
```json
{
  "success": true,
  "count": 5,
  "peers": [
    {
      "id": 1,
      "host": "gate.orgon.space",
      "port": 80,
      "node_id": "cb622f4f...",
      "active": true,
      "manual_added": true,
      "last_checked": "2025-11-03T10:30:00Z",
      "created_at": "2025-11-03T09:00:00Z",
      "updated_at": "2025-11-03T10:30:00Z"
    }
  ]
}
```

**Примеры:**
```bash
# cURL
curl http://localhost:8080/api/peers

# PowerShell
Invoke-RestMethod -Uri "http://localhost:8080/api/peers"

# HTTPie
http GET localhost:8080/api/peers
```

---

## 2. POST /api/peer

**Описание:** Добавить один пир вручную

**Тело запроса:**
```json
{
  "host": "88.204.157.45",
  "port": 19888
}
```

**Ответ:**
```json
{
  "success": true,
  "message": "Пир добавлен",
  "peer": {
    "host": "88.204.157.45",
    "port": 19888
  }
}
```

**Примеры:**
```bash
# cURL
curl -X POST http://localhost:8080/api/peer \
  -H "Content-Type: application/json" \
  -d '{"host": "88.204.157.45", "port": 19888}'

# PowerShell
$body = @{ host = "88.204.157.45"; port = 19888 } | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/peer" -Method Post -Body $body -ContentType "application/json"

# HTTPie
http POST localhost:8080/api/peer host="88.204.157.45" port:=19888
```

---

## 3. POST /api/peers

**Описание:** Добавить несколько пиров одновременно

**Тело запроса:**
```json
{
  "peers": [
    {"host": "88.204.157.45", "port": 19888},
    {"host": "84.252.157.90", "port": 19888},
    {"host": "178.90.103.172", "port": 19888}
  ]
}
```

**Ответ:**
```json
{
  "success": true,
  "added": 3,
  "message": "Пиры добавлены"
}
```

**Примеры:**
```bash
# cURL
curl -X POST http://localhost:8080/api/peers \
  -H "Content-Type: application/json" \
  -d '{
    "peers": [
      {"host": "88.204.157.45", "port": 19888},
      {"host": "84.252.157.90", "port": 19888}
    ]
  }'

# PowerShell
$body = @{
    peers = @(
        @{ host = "88.204.157.45"; port = 19888 },
        @{ host = "84.252.157.90"; port = 19888 }
    )
} | ConvertTo-Json -Depth 3
Invoke-RestMethod -Uri "http://localhost:8080/api/peers" -Method Post -Body $body -ContentType "application/json"
```

---

## 4. DELETE /api/peers/{host}/{port}

**Описание:** Удалить пир из базы данных

**Параметры URL:**
- `host` - IP адрес или домен
- `port` - Порт

**Ответ:**
```json
{
  "success": true,
  "message": "Пир удален"
}
```

**Примеры:**
```bash
# cURL
curl -X DELETE http://localhost:8080/api/peers/88.204.157.45/19888

# PowerShell
Invoke-RestMethod -Uri "http://localhost:8080/api/peers/88.204.157.45/19888" -Method Delete

# HTTPie
http DELETE localhost:8080/api/peers/88.204.157.45/19888
```

---

## 5. GET /health

**Описание:** Проверка состояния сервиса

**Ответ:**
```json
{
  "status": "ok"
}
```

**Примеры:**
```bash
# cURL
curl http://localhost:8080/health

# PowerShell
Invoke-RestMethod -Uri "http://localhost:8080/health"

# HTTPie
http GET localhost:8080/health
```

---

## 🔄 Сценарии использования

### Первый запуск: добавить начальные пиры

```bash
# Добавить один пир
curl -X POST http://localhost:8080/api/peer \
  -H "Content-Type: application/json" \
  -d '{"host": "gate.orgon.space", "port": 80}'

# Или добавить несколько сразу
curl -X POST http://localhost:8080/api/peers \
  -H "Content-Type: application/json" \
  -d '{
    "peers": [
      {"host": "88.204.157.45", "port": 19888},
      {"host": "84.252.157.90", "port": 19888}
    ]
  }'
```

### Мониторинг: посмотреть все пиры

```bash
# Получить список
curl http://localhost:8080/api/peers

# Только активные (с jq)
curl -s http://localhost:8080/api/peers | jq '.peers[] | select(.active == true)'

# Подсчет активных
curl -s http://localhost:8080/api/peers | jq '[.peers[] | select(.active == true)] | length'
```

### Очистка: удалить неактивный пир

```bash
curl -X DELETE http://localhost:8080/api/peers/88.204.157.45/19888
```

---

## 🛡️ Коды ответов

| Код | Описание |
|-----|----------|
| 200 | Успешный запрос |
| 400 | Неверный формат данных |
| 405 | Метод не поддерживается |
| 500 | Внутренняя ошибка сервера |

---

## 📝 Особенности

### Автоматическая фильтрация
Следующие адреса автоматически игнорируются:
- `127.0.0.1`
- `localhost`
- `10.*.*.*` (внутренние сети)

### Уникальность пиров
- Комбинация `(host, port)` уникальна
- При повторном добавлении существующего пира - данные обновляются

### Флаг manual_added
- При добавлении через API: `manual_added = true`
- При автоматическом обнаружении воркером: `manual_added = false`
- Полезно для отслеживания источника пиров

---

## 🧪 Тестирование

### Bash скрипт
```bash
bash test_api.sh
```

### PowerShell скрипт
```powershell
.\test_api.ps1
```

### Postman Collection
Импортируйте коллекцию из `API_EXAMPLES.md`

---

## 📚 Дополнительно

Смотрите также:
- [API_EXAMPLES.md](API_EXAMPLES.md) - Подробные примеры для всех языков
- [QUICKSTART.md](QUICKSTART.md) - Быстрый старт
- [README.md](README.md) - Основная документация

