# Orgon Map - Обзор проекта

## 📋 Описание

**Orgon Map** - это сервис на Go для автоматического мониторинга и картографирования пиров в сети Orgon. Сервис автоматически обнаруживает новые ноды, опрашивает их и строит полную карту сети.

## ✨ Основные возможности

- 🔍 **Автоматическое обнаружение** - рекурсивный поиск новых нод через пиры
- ⏰ **Периодический опрос** - каждый час проверяет все известные ноды
- 💾 **PostgreSQL хранилище** - надежное хранение данных без ORM
- 🌐 **REST API** - простой API для управления пирами
- 🚀 **Docker поддержка** - готовая конфигурация для развертывания
- 📊 **Статистика** - отслеживание активных и неактивных нод

## 📁 Структура проекта

```
orgon-map/
├── app/                 # Исходный код Go
│   ├── main.go         # Точка входа приложения
│   ├── models.go       # Структуры данных
│   ├── database.go     # Работа с PostgreSQL
│   ├── api.go          # HTTP API сервер
│   └── worker.go       # Фоновый воркер для опроса
├── go.mod              # Go модули
├── go.sum              # Зависимости
├── Dockerfile          # Docker образ
├── docker-compose.yml  # Docker Compose конфиг
├── Makefile            # Команды для сборки
├── README.md           # Основная документация
├── QUICKSTART.md       # Быстрый старт
├── ARCHITECTURE.md     # Архитектура проекта
├── API_EXAMPLES.md     # Примеры API запросов
├── API_ROUTES.md       # Список всех роутов
├── PROJECT_OVERVIEW.md # Этот файл
├── test_api.sh         # Bash скрипт тестирования
└── test_api.ps1        # PowerShell скрипт тестирования
```

## 🚀 Быстрый старт

### Docker (рекомендуется)

```bash
# 1. Запустить
docker-compose up -d

# 2. Добавить первый пир
curl -X POST http://localhost:8080/api/peers \
  -H "Content-Type: application/json" \
  -d '{"peer": {"host": "gate.orgon.space", "port": 80}}'

# 3. Посмотреть логи
docker-compose logs -f app
```

### Локально

```bash
# 1. Установить зависимости
go mod download

# 2. Настроить БД
export DB_HOST=localhost
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=orgon_map

# 3. Запустить
go run .
```

## 🔧 Технологии

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.21+ |
| БД | PostgreSQL 12+ |
| HTTP Router | net/http (стандартная библиотека) |
| DB Driver | github.com/lib/pq |
| ORM | Нет (чистый SQL) |
| Контейнеризация | Docker & Docker Compose |

## 📡 API Endpoints

| Метод | Путь | Описание |
|-------|------|----------|
| `GET` | `/api/peers` | Получить все пиры |
| `POST` | `/api/peer` | Добавить один пир |
| `POST` | `/api/peers` | Добавить несколько пиров |
| `DELETE` | `/api/peers/:host/:port` | Удалить пир |
| `GET` | `/health` | Health check |

## 🗄️ База данных

### Таблица `peers`

| Поле | Тип | Описание |
|------|-----|----------|
| id | SERIAL | Primary key |
| host | VARCHAR(255) | IP адрес |
| port | INTEGER | Порт |
| node_id | VARCHAR(255) | ID ноды |
| active | BOOLEAN | Активна ли |
| manual_added | BOOLEAN | Добавлена вручную |
| last_checked | TIMESTAMP | Последняя проверка |
| created_at | TIMESTAMP | Дата создания |
| updated_at | TIMESTAMP | Дата обновления |

**Индексы:**
- UNIQUE(host, port)
- INDEX(host, port)
- INDEX(last_checked)

## 🔄 Как это работает

```
1. Пользователь добавляет первый пир через API
   ↓
2. Воркер опрашивает пир: GET /wallet/getnodeinfo
   ↓
3. Получает список пиров из поля "peerList"
   ↓
4. Добавляет новые пиры в БД
   ↓
5. Рекурсивно опрашивает новые пиры
   ↓
6. Повторяет каждый час для всех пиров
```

## 📊 Примеры использования

### Добавить пир

```bash
# Один пир
curl -X POST http://localhost:8080/api/peer \
  -H "Content-Type: application/json" \
  -d '{"host": "gate.orgon.space", "port": 80}'

# Несколько пиров
curl -X POST http://localhost:8080/api/peers \
  -H "Content-Type: application/json" \
  -d '{"peers": [{"host": "88.204.157.45", "port": 19888}]}'
```

### Посмотреть все пиры

```bash
curl http://localhost:8080/api/peers | jq
```

### Статистика

```bash
curl -s http://localhost:8080/api/peers | jq '{
  total: .count,
  active: [.peers[] | select(.active == true)] | length,
  manual: [.peers[] | select(.manual_added == true)] | length
}'
```

## 🛠️ Makefile команды

```bash
make help           # Показать справку
make build          # Собрать приложение
make run            # Запустить локально
make docker-up      # Запустить в Docker
make docker-down    # Остановить Docker
make docker-logs    # Показать логи
make test-api       # Тестировать API
make clean          # Очистить
make db-shell       # Подключиться к БД
make db-stats       # Статистика БД
```

## 🔐 Переменные окружения

```bash
DB_HOST=localhost        # default: localhost
DB_PORT=5432            # default: 5432
DB_USER=postgres        # default: postgres
DB_PASSWORD=postgres    # default: postgres
DB_NAME=orgon_map       # default: orgon_map
```

## 📝 Логи

Сервис выводит понятные логи:

```
✓ Подключение к БД успешно
✓ API сервер запущен на :8080
✓ Воркер запущен, интервал опроса: 1h0m0s
→ Начинаем опрос 5 пир(ов)
✓ gate.orgon.space:80 - найдено 9 пир(ов)
  + Новый пир: 88.204.157.45:19888
  + Новый пир: 84.252.157.90:19888
✓ Опрос завершен. Добавлено новых пиров: 7
```

## 🎯 Особенности реализации

### Безопасность
- ✅ Фильтрация локальных адресов (127.0.0.1, 10.*.*.*)
- ✅ HTTP timeouts (10 секунд)
- ✅ Prepared statements (защита от SQL injection)
- ✅ UNIQUE constraint на (host, port) - защита от дубликатов

### Производительность
- ✅ Пауза между запросами (2 секунды)
- ✅ Рекурсивная проверка новых пиров в goroutines
- ✅ Индексы на часто используемые поля
- ✅ Connection pooling для БД

### Надежность
- ✅ Graceful shutdown
- ✅ Автоматическое создание таблиц
- ✅ Обработка ошибок подключения
- ✅ Логирование всех операций

## 📚 Документация

- [README.md](README.md) - основная документация
- [QUICKSTART.md](QUICKSTART.md) - быстрый старт
- [ARCHITECTURE.md](ARCHITECTURE.md) - архитектура проекта
- [API_EXAMPLES.md](API_EXAMPLES.md) - примеры API запросов

## 🧪 Тестирование

### Bash
```bash
bash test_api.sh
```

### PowerShell
```powershell
.\test_api.ps1
```

### Вручную
```bash
# Health check
curl http://localhost:8080/health

# Добавить пир
curl -X POST http://localhost:8080/api/peers \
  -H "Content-Type: application/json" \
  -d '{"peer": {"host": "gate.orgon.space", "port": 80}}'

# Получить все
curl http://localhost:8080/api/peers
```

## 🐛 Troubleshooting

### Сервис не запускается
```bash
docker-compose logs app
```

### БД недоступна
```bash
docker-compose restart postgres
docker-compose logs postgres
```

### Очистить все данные
```bash
docker-compose down -v
```

### Пересобрать
```bash
docker-compose up -d --build
```

## 🔮 Возможные улучшения

- [ ] Параллельная обработка пиров (goroutines pool)
- [ ] WebSocket для real-time обновлений
- [ ] Графический интерфейс (карта сети)
- [ ] Метрики и мониторинг (Prometheus)
- [ ] Rate limiting на API
- [ ] Аутентификация (JWT)
- [ ] HTTPS поддержка
- [ ] Экспорт данных (JSON, CSV)
- [ ] Фильтры и поиск в API
- [ ] История изменений пиров

## 📄 Лицензия

MIT

## 👨‍💻 Автор

Проект разработан для мониторинга сети Orgon.

---

**Версия:** 1.0.0  
**Дата:** 2025-11-03

