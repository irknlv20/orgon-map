# 🎉 Обновления проекта

## ✅ Что изменилось

### 1. 📁 Новая структура проекта

Все Go файлы теперь в папке `app/`:

```
orgon-map/
├── app/                   # ← Исходный код Go
│   ├── main.go           # Точка входа
│   ├── models.go         # Модели
│   ├── database.go       # БД
│   ├── api.go            # API сервер
│   └── worker.go         # Воркер
├── go.mod                # Go модули
├── Dockerfile            # ← Обновлен
├── docker-compose.yml    # Без изменений
├── Makefile              # Без изменений
├── test_api.sh           # ← Обновлен
├── test_api.ps1          # ← Обновлен
└── *.md                  # ← Документация обновлена
```

**Преимущества:**
- ✅ Чистая структура проекта
- ✅ Go файлы отдельно от Docker и документации
- ✅ Проще навигация
- ✅ Стандартная практика для Go проектов

---

### 2. 🆕 Новый API роут для одного пира

Добавлен удобный роут `POST /api/peer` для добавления одного пира:

**Раньше:**
```bash
curl -X POST http://localhost:8080/api/peers \
  -H "Content-Type: application/json" \
  -d '{"peer": {"host": "gate.orgon.space", "port": 80}}'
```

**Теперь (проще!):**
```bash
curl -X POST http://localhost:8080/api/peer \
  -H "Content-Type: application/json" \
  -d '{"host": "gate.orgon.space", "port": 80}'
```

**PowerShell (проще!):**
```powershell
$body = @{ host = "gate.orgon.space"; port = 80 } | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/peer" -Method Post -Body $body -ContentType "application/json"
```

---

### 3. 📡 Обновленные API endpoints

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/api/peers` | Получить все пиры |
| **POST** | **`/api/peer`** | **Добавить один пир** ⭐ НОВЫЙ |
| POST | `/api/peers` | Добавить несколько пиров |
| DELETE | `/api/peers/:host/:port` | Удалить пир |
| GET | `/health` | Health check |

---

## 🚀 Как использовать

### Запуск (без изменений)

```bash
# Docker
docker-compose up -d

# Локально
go run app/*.go
```

### Добавление пиров

**Один пир (НОВЫЙ способ):**
```bash
curl -X POST http://localhost:8080/api/peer \
  -H "Content-Type: application/json" \
  -d '{"host": "gate.orgon.space", "port": 80}'
```

**Несколько пиров:**
```bash
curl -X POST http://localhost:8080/api/peers \
  -H "Content-Type: application/json" \
  -d '{
    "peers": [
      {"host": "88.204.157.45", "port": 19888},
      {"host": "84.252.157.90", "port": 19888}
    ]
  }'
```

---

## 📚 Документация

### Новые файлы:
- **`API_ROUTES.md`** - Полное описание всех API endpoints
- **`CHANGELOG.md`** - История изменений
- **`UPDATES.md`** - Этот файл

### Обновленные файлы:
- `README.md` - обновлена структура
- `API_EXAMPLES.md` - добавлены примеры нового роута
- `ARCHITECTURE.md` - описание новой структуры
- `QUICKSTART.md` - обновлены команды
- `PROJECT_OVERVIEW.md` - актуализирован
- `WINDOWS_GUIDE.md` - обновлен для Windows
- `SUMMARY.md` - финальная сводка

---

## ✨ Что осталось без изменений

- ✅ Функциональность полностью сохранена
- ✅ Docker Compose работает так же
- ✅ База данных без изменений
- ✅ Worker работает как раньше
- ✅ Все старые API endpoints работают

---

## 🧪 Тестирование

Оба скрипта обновлены для нового роута:

```bash
# Linux/Mac
bash test_api.sh

# Windows
.\test_api.ps1
```

---

## 💡 Быстрый старт

1. **Запустить:**
```bash
docker-compose up -d
```

2. **Добавить первый пир (новый способ):**
```bash
curl -X POST http://localhost:8080/api/peer \
  -H "Content-Type: application/json" \
  -d '{"host": "gate.orgon.space", "port": 80}'
```

3. **Посмотреть логи:**
```bash
docker-compose logs -f app
```

4. **Проверить пиры:**
```bash
curl http://localhost:8080/api/peers
```

---

## 📖 Полезные ссылки

- [API_ROUTES.md](API_ROUTES.md) - Все API endpoints
- [QUICKSTART.md](QUICKSTART.md) - Быстрый старт
- [API_EXAMPLES.md](API_EXAMPLES.md) - Примеры запросов
- [WINDOWS_GUIDE.md](WINDOWS_GUIDE.md) - Гайд для Windows

---

**Версия:** 1.1.0  
**Дата обновления:** 2025-11-03

