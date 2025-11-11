# Быстрый старт

## Вариант 1: Запуск с Docker (рекомендуется)

### 1. Запустить сервис
```bash
docker-compose up -d
```

### 2. Проверить что все работает
```bash
curl http://localhost:8080/health
```

### 3. Добавить первый пир
```bash
curl -X POST http://localhost:8080/api/peers \
  -H "Content-Type: application/json" \
  -d '{"peer": {"host": "gate.orgon.space", "port": 80}}'
```

### 4. Посмотреть логи
```bash
docker-compose logs -f app
```

### 5. Остановить сервис
```bash
docker-compose down
```

---

## Вариант 2: Локальный запуск

### 1. Установить PostgreSQL
```bash
# Создать базу данных
createdb orgon_map
```

### 2. Установить зависимости
```bash
go mod download
```

### 3. Настроить переменные окружения (если нужно)
```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=orgon_map
```

### 4. Запустить сервис
```bash
go run .
```

---

## Первые шаги

### Добавить начальные пиры
```bash
# Один пир (новый роут)
curl -X POST http://localhost:8080/api/peer \
  -H "Content-Type: application/json" \
  -d '{"host": "gate.orgon.space", "port": 80}'

# Несколько пиров
curl -X POST http://localhost:8080/api/peers \
  -H "Content-Type: application/json" \
  -d '{
    "peers": [
      {"host": "88.204.157.45", "port": 19888},
      {"host": "84.252.157.90", "port": 19888},
      {"host": "178.90.103.172", "port": 19888}
    ]
  }'
```

### Посмотреть все пиры
```bash
curl http://localhost:8080/api/peers | jq
```

### Удалить пир
```bash
curl -X DELETE http://localhost:8080/api/peers/88.204.157.45/19888
```

---

## Что происходит дальше?

1. **Сразу после старта**: Воркер начнет опрашивать добавленные пиры
2. **Через 1-2 минуты**: В логах увидите новые обнаруженные пиры
3. **Каждый час**: Автоматический опрос всех известных пиров
4. **Постоянно**: Карта сети растет автоматически

---

## Полезные команды

### Проверить сколько пиров в базе
```bash
curl -s http://localhost:8080/api/peers | jq '.count'
```

### Посмотреть только активные пиры
```bash
curl -s http://localhost:8080/api/peers | jq '.peers[] | select(.active == true)'
```

### Посмотреть пиры добавленные вручную
```bash
curl -s http://localhost:8080/api/peers | jq '.peers[] | select(.manual_added == true)'
```

### Посмотреть последние добавленные пиры
```bash
curl -s http://localhost:8080/api/peers | jq '.peers[:10]'
```

---

## Мониторинг

### Docker логи
```bash
# Все логи
docker-compose logs app

# Следить за логами в реальном времени
docker-compose logs -f app

# Последние 100 строк
docker-compose logs --tail=100 app
```

### Подключиться к БД
```bash
# Через Docker
docker exec -it orgon-map-db psql -U postgres -d orgon_map

# Локально
psql -U postgres -d orgon_map
```

### SQL запросы
```sql
-- Количество пиров
SELECT COUNT(*) FROM peers;

-- Активные пиры
SELECT host, port, last_checked FROM peers WHERE active = true;

-- Последние добавленные
SELECT host, port, created_at FROM peers ORDER BY created_at DESC LIMIT 10;

-- Статистика
SELECT 
  COUNT(*) as total,
  COUNT(*) FILTER (WHERE active = true) as active,
  COUNT(*) FILTER (WHERE manual_added = true) as manual
FROM peers;
```

---

## Troubleshooting

### Сервис не запускается
```bash
# Проверить логи
docker-compose logs app

# Проверить БД
docker-compose logs postgres
```

### БД недоступна
```bash
# Перезапустить БД
docker-compose restart postgres

# Проверить что порт свободен
lsof -i :5432  # Linux/Mac
netstat -ano | findstr :5432  # Windows
```

### Очистить все данные
```bash
docker-compose down -v
```

### Пересобрать приложение
```bash
docker-compose up -d --build
```

