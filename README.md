# Orgon Map - Сервис мониторинга пиров нод

Сервис на Go для автоматического обнаружения и мониторинга пиров в сети Orgon.

## Функционал

- 🔍 Автоматический опрос нод каждый час
- 💾 Хранение информации о пирах в PostgreSQL
- 🌐 REST API для управления пирами
- 🔄 Рекурсивное обнаружение новых нод

## Требования

- Go 1.21+
- PostgreSQL 12+

## Установка

1. Клонируйте репозиторий
2. Установите зависимости:
```bash
go mod download
```

3. Создайте базу данных PostgreSQL:
```sql
CREATE DATABASE orgon_map;
```

4. Настройте переменные окружения (опционально):
```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=orgon_map
```

5. Запустите сервис:
```bash
go run .
```

## API Endpoints

### Получить все пиры
```bash
GET http://localhost:8080/api/peers
```

**Ответ:**
```json
{
  "success": true,
  "count": 5,
  "peers": [...]
}
```

### Добавить один пир
```bash
POST http://localhost:8080/api/peer
Content-Type: application/json

{
  "host": "gate.orgon.space",
  "port": 80
}
```

### Добавить несколько пиров
```bash
POST http://localhost:8080/api/peers
Content-Type: application/json

{
  "peers": [
    {"host": "88.204.157.45", "port": 19888},
    {"host": "84.252.157.90", "port": 19888}
  ]
}
```

Или добавить несколько пиров:
```bash
POST http://localhost:8080/api/peers
Content-Type: application/json

{
  "peers": [
    {"host": "gate.orgon.space", "port": 80},
    {"host": "88.204.157.45", "port": 19888}
  ]
}
```

### Удалить пир
```bash
DELETE http://localhost:8080/api/peers/88.204.157.45/19888
```

### Health Check
```bash
GET http://localhost:8080/health
```

## Как это работает

1. **Старт**: При запуске сервис создает таблицы в БД (если их нет)
2. **Добавление**: Вы добавляете первые пиры через API (они помечаются флагом `manual_added`)
3. **Опрос**: Воркер каждый час опрашивает все пиры из БД
4. **Обнаружение**: Новые пиры автоматически добавляются и тоже опрашиваются
5. **Рекурсия**: Процесс повторяется для новых нод, строя карту всей сети

## Структура БД

```sql
CREATE TABLE peers (
    id SERIAL PRIMARY KEY,
    host VARCHAR(255) NOT NULL,
    port INTEGER NOT NULL,
    node_id VARCHAR(255),
    active BOOLEAN DEFAULT false,
    manual_added BOOLEAN DEFAULT false,
    last_checked TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(host, port)
);
```

## Примеры использования

### Добавить первый пир:
```bash
curl -X POST http://localhost:8080/api/peers \
  -H "Content-Type: application/json" \
  -d '{"peer": {"host": "gate.orgon.space", "port": 80}}'
```

### Посмотреть все пиры:
```bash
curl http://localhost:8080/api/peers
```

### Удалить пир:
```bash
curl -X DELETE http://localhost:8080/api/peers/gate.orgon.space/80
```

## Логи

Сервис выводит подробные логи о своей работе:
- ✓ Успешные операции
- ✗ Ошибки
- → Процесс выполнения
- + Новые пиры

## Фильтрация

Сервис автоматически игнорирует:
- Локальные адреса (127.0.0.1, localhost)
- Внутренние сети (10.x.x.x)

## Разработка

```
orgon-map/
├── app/              # Исходный код Go
│   ├── main.go      # Точка входа
│   ├── models.go    # Структуры данных
│   ├── database.go  # Работа с БД
│   ├── api.go       # HTTP API сервер
│   └── worker.go    # Воркер опроса нод
├── go.mod           # Go модули
├── Dockerfile       # Docker образ
└── *.md            # Документация
```

