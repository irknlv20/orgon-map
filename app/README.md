# Исходный код Orgon Map

Эта папка содержит весь Go код приложения.

## 📁 Файлы

### `main.go`
**Точка входа приложения**

Отвечает за:
- Инициализацию подключения к БД
- Создание таблиц
- Запуск фонового воркера
- Запуск HTTP API сервера
- Graceful shutdown при завершении

### `models.go`
**Структуры данных**

Определяет модели:
- `Peer` - модель пира в БД
- `AddPeerRequest` - запрос для добавления пира
- `NodeInfoResponse` - ответ от внешней ноды
- `PeerInfo` - информация о пире из API ноды

### `database.go`
**Слой работы с PostgreSQL**

Функции:
- `InitDB()` - подключение к базе данных
- `CreateTables()` - создание таблиц и индексов
- `GetAllPeers()` - получить все пиры
- `AddPeer()` - добавить пир
- `UpdatePeerInfo()` - обновить информацию о пире
- `DeletePeer()` - удалить пир
- `PeerExists()` - проверить существование

**Особенности:**
- Без ORM, чистый SQL
- Prepared statements
- Автоматическая фильтрация локальных адресов

### `api.go`
**HTTP API сервер**

Эндпоинты:
- `GET /api/peers` - получить все пиры
- `POST /api/peer` - добавить один пир
- `POST /api/peers` - добавить несколько пиров
- `DELETE /api/peers/{host}/{port}` - удалить пир
- `GET /health` - health check

**Особенности:**
- Стандартная библиотека `net/http`
- JSON ответы
- Валидация входных данных
- Подробное логирование

### `worker.go`
**Фоновый воркер**

Задачи:
- Периодический опрос нод (каждый час)
- Получение списка пиров от каждой ноды
- Автоматическое добавление новых пиров
- Обновление статусов активности
- Рекурсивная проверка новых нод

**Особенности:**
- HTTP timeout 10 секунд
- Пауза 2 секунды между запросами
- Goroutines для новых пиров
- Graceful shutdown

## 🔧 Разработка

### Запуск локально

```bash
# Из корня проекта
go run app/*.go

# Или сначала собрать
go build -o orgon-map app/*.go
./orgon-map
```

### Тестирование

```bash
# Форматирование
go fmt ./app

# Проверка
go vet ./app

# Зависимости
go mod download
go mod tidy
```

### Структура пакетов

Все файлы в одном пакете `main`:
```go
package main

import (
    "database/sql"
    "log"
    // ...
)
```

Это простая структура для небольшого приложения. При росте можно разделить на пакеты:
- `app/cmd/server/` - main.go
- `app/internal/api/` - api.go
- `app/internal/database/` - database.go
- `app/internal/models/` - models.go
- `app/internal/worker/` - worker.go

## 🐳 Docker

Dockerfile копирует эти файлы и собирает бинарник:

```dockerfile
COPY app/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o orgon-map .
```

## 📚 Документация

Полная документация проекта в корне:
- [../README.md](../README.md) - Основная документация
- [../ARCHITECTURE.md](../ARCHITECTURE.md) - Архитектура
- [../API_ROUTES.md](../API_ROUTES.md) - API endpoints

