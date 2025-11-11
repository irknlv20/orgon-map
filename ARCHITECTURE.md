# Архитектура проекта

## Общая схема

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │ HTTP
       ▼
┌─────────────────────────────────────┐
│          API Server (port 8080)     │
│  ┌──────────────────────────────┐   │
│  │  GET  /api/peers             │   │
│  │  POST /api/peers             │   │
│  │  DELETE /api/peers/:host/:port│  │
│  └──────────────────────────────┘   │
└─────────────┬───────────────────────┘
              │
              ▼
┌─────────────────────────────────────┐
│         Database Layer              │
│  ┌──────────────────────────────┐   │
│  │  AddPeer()                   │   │
│  │  GetAllPeers()               │   │
│  │  UpdatePeerInfo()            │   │
│  │  DeletePeer()                │   │
│  │  PeerExists()                │   │
│  └──────────────────────────────┘   │
└─────────────┬───────────────────────┘
              │
              ▼
┌─────────────────────────────────────┐
│       PostgreSQL Database           │
│         Table: peers                │
└─────────────────────────────────────┘

┌─────────────────────────────────────┐
│      Worker (Background)            │
│  ┌──────────────────────────────┐   │
│  │  Every 1 hour:               │   │
│  │  1. Get all peers from DB    │   │
│  │  2. Fetch node info from each│   │
│  │  3. Extract peer list        │   │
│  │  4. Add new peers to DB      │   │
│  │  5. Update peer status       │   │
│  └──────────────────────────────┘   │
└─────────────┬───────────────────────┘
              │
              ▼
┌─────────────────────────────────────┐
│         External Nodes              │
│   http://node:port/wallet/          │
│         getnodeinfo                 │
└─────────────────────────────────────┘
```

## Структура файлов

```
orgon-map/
├── app/                      # Исходный код
│   ├── main.go              # Точка входа
│   ├── models.go            # Модели данных
│   ├── database.go          # Слой БД
│   ├── api.go               # API сервер
│   └── worker.go            # Воркер
├── go.mod                   # Go модули
├── Dockerfile               # Docker
├── docker-compose.yml       # Compose
├── Makefile                # Утилиты
└── *.md                    # Документация
```

## Компоненты

### 1. app/main.go
**Точка входа приложения**

- Инициализация подключения к БД
- Создание таблиц
- Запуск воркера в фоне
- Запуск HTTP сервера
- Обработка graceful shutdown

### 2. models.go
**Структуры данных**

```go
type Peer struct {
    ID          int
    Host        string    // IP адрес
    Port        int       // Порт
    NodeID      string    // Уникальный ID ноды
    Active      bool      // Активна ли
    ManualAdded bool      // Добавлена вручную
    LastChecked *time.Time // Последняя проверка
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

### 3. database.go
**Слой работы с БД**

Функции:
- `InitDB()` - подключение к PostgreSQL
- `CreateTables()` - создание таблиц
- `GetAllPeers()` - получить все пиры
- `AddPeer()` - добавить пир (с deduplication)
- `UpdatePeerInfo()` - обновить инфу после проверки
- `DeletePeer()` - удалить пир
- `PeerExists()` - проверка существования

Особенности:
- Использует `database/sql` без ORM
- UNIQUE constraint на (host, port)
- Автоматическая фильтрация localhost и локальных IP

### 4. api.go
**HTTP API сервер**

Эндпоинты:

| Метод | Путь | Описание |
|-------|------|----------|
| GET | /api/peers | Получить все пиры |
| POST | /api/peer | Добавить один пир |
| POST | /api/peers | Добавить несколько пиров |
| DELETE | /api/peers/:host/:port | Удалить пир |
| GET | /health | Health check |

Форматы запросов:

**POST /api/peer (один пир):**
```json
{
  "host": "88.204.157.45",
  "port": 19888
}
```

**POST /api/peers (массив пиров):**
```json
{
  "peers": [
    {"host": "88.204.157.45", "port": 19888},
    {"host": "84.252.157.90", "port": 19888}
  ]
}
```

### 5. worker.go
**Фоновый воркер**

Алгоритм работы:

```
1. Запуск при старте приложения
2. Немедленная первая проверка
3. Цикл каждый час:
   
   ┌─────────────────────────────┐
   │ Получить все пиры из БД     │
   └──────────┬──────────────────┘
              │
              ▼
   ┌─────────────────────────────┐
   │ Для каждого пира:           │
   │  - Запрос к API ноды        │
   │  - Получить список пиров    │
   │  - Обновить статус          │
   └──────────┬──────────────────┘
              │
              ▼
   ┌─────────────────────────────┐
   │ Для каждого нового пира:    │
   │  - Добавить в БД            │
   │  - Попробовать опросить     │
   │  - Добавить его пиры        │
   └─────────────────────────────┘
```

Особенности:
- HTTP timeout 10 секунд
- Пауза 2 секунды между запросами
- Рекурсивная проверка новых пиров
- Автоматическое обновление статуса active

## База данных

### Схема таблицы peers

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

CREATE INDEX idx_peers_host_port ON peers(host, port);
CREATE INDEX idx_peers_last_checked ON peers(last_checked);
```

### Поля:

- **id** - автоинкремент, primary key
- **host** - IP адрес ноды
- **port** - порт ноды
- **node_id** - уникальный идентификатор ноды из API
- **active** - активна ли нода (проверяется воркером)
- **manual_added** - флаг что пир добавлен через API (не автоматически)
- **last_checked** - время последней проверки воркером
- **created_at** - когда добавлен
- **updated_at** - когда обновлен

## Поток данных

### 1. Добавление первого пира (вручную)

```
User → POST /api/peers → AddPeer(manual=true) → DB
                                              ↓
                                        [host, port, manual_added=true]
```

### 2. Автоматическое обнаружение

```
Worker (every hour)
    ↓
GetAllPeers() → [peer1, peer2, ...]
    ↓
For each peer:
    ↓
HTTP GET http://peer:port/wallet/getnodeinfo
    ↓
Parse response.peerList
    ↓
For each new peer:
    ↓
AddPeer(manual=false) → DB
    ↓
Recursively check new peer
```

### 3. Получение списка пиров

```
User → GET /api/peers → GetAllPeers() → DB
                            ↓
                    JSON Response
```

## Конфигурация

### Переменные окружения:

```bash
DB_HOST=localhost      # Хост PostgreSQL
DB_PORT=5432          # Порт PostgreSQL
DB_USER=postgres      # Пользователь
DB_PASSWORD=postgres  # Пароль
DB_NAME=orgon_map     # Имя БД
```

### Константы:

- **API Port**: 8080
- **Worker Interval**: 1 час
- **HTTP Timeout**: 10 секунд
- **Request Delay**: 2 секунды

## Логика фильтрации

Игнорируются следующие адреса:
- `127.0.0.1` (localhost)
- `localhost`
- `10.*.*.*` (внутренние сети)

Это позволяет избежать добавления недоступных из интернета нод.

## Масштабирование

### Текущие ограничения:
- Один инстанс воркера
- Последовательная обработка пиров
- In-memory состояние воркера

### Возможные улучшения:
1. **Параллельная обработка**: goroutines для одновременных запросов
2. **Distributed locking**: для запуска нескольких инстансов
3. **Очередь задач**: Redis/RabbitMQ для распределенной обработки
4. **Кеширование**: Redis для быстрого доступа к активным пирам
5. **Rate limiting**: ограничение частоты запросов к нодам

## Безопасность

### Текущие меры:
- Фильтрация локальных адресов
- HTTP timeouts
- Prepared statements (защита от SQL injection)

### Рекомендации для production:
1. HTTPS для API
2. Аутентификация API (JWT, API keys)
3. Rate limiting на API эндпоинты
4. CORS настройки
5. SSL для PostgreSQL
6. Валидация входных данных
7. Мониторинг и алерты

