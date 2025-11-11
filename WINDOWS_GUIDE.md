# Руководство для Windows

## 🪟 Установка и запуск на Windows

### Предварительные требования

1. **Docker Desktop для Windows**
   - Скачайте: https://www.docker.com/products/docker-desktop
   - Установите и запустите Docker Desktop
   - Убедитесь что Docker работает: откройте PowerShell и выполните `docker --version`

2. **Git для Windows** (опционально)
   - Скачайте: https://git-scm.com/download/win

3. **Go 1.21+** (если хотите запускать без Docker)
   - Скачайте: https://golang.org/dl/

## 🚀 Вариант 1: Запуск через Docker (Рекомендуется)

### Шаг 1: Откройте PowerShell

Нажмите `Win + X` и выберите "Windows PowerShell" или "Terminal"

### Шаг 2: Перейдите в папку проекта

```powershell
cd C:\Users\alibi\Desktop\ORIS\orgon-map
```

### Шаг 3: Запустите Docker Compose

```powershell
docker-compose up -d
```

Вы увидите что-то вроде:
```
[+] Running 3/3
 ✔ Network orgon-map_default      Created
 ✔ Container orgon-map-db         Started
 ✔ Container orgon-map-app        Started
```

### Шаг 4: Проверьте что сервис работает

```powershell
Invoke-RestMethod -Uri "http://localhost:8080/health" -Method Get
```

Должны увидеть:
```
status
------
ok
```

### Шаг 5: Добавьте первый пир

```powershell
$body = @{
    host = "gate.orgon.space"
    port = 80
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/api/peer" `
  -Method Post `
  -Body $body `
  -ContentType "application/json"
```

### Шаг 6: Посмотрите логи

```powershell
docker-compose logs -f app
```

Для остановки просмотра логов нажмите `Ctrl + C`

### Шаг 7: Посмотрите все пиры

```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/peers" -Method Get
```

## 🛠️ Вариант 2: Локальный запуск (без Docker)

### Шаг 1: Установите PostgreSQL

1. Скачайте PostgreSQL: https://www.postgresql.org/download/windows/
2. Установите с настройками по умолчанию
3. Запомните пароль для пользователя `postgres`

### Шаг 2: Создайте базу данных

Откройте pgAdmin или используйте psql:

```powershell
# Откройте SQL Shell (psql)
# Введите пароль postgres
CREATE DATABASE orgon_map;
```

### Шаг 3: Установите Go

1. Скачайте: https://golang.org/dl/
2. Установите с настройками по умолчанию
3. Проверьте: `go version`

### Шаг 4: Настройте переменные окружения

```powershell
$env:DB_HOST="localhost"
$env:DB_PORT="5432"
$env:DB_USER="postgres"
$env:DB_PASSWORD="ваш_пароль"
$env:DB_NAME="orgon_map"
```

### Шаг 5: Установите зависимости

```powershell
cd C:\Users\alibi\Desktop\ORIS\orgon-map
go mod download
```

### Шаг 6: Запустите сервис

```powershell
go run .
```

Вы должны увидеть:
```
✓ Подключение к БД успешно
✓ API сервер запущен на :8080
✓ Воркер запущен, интервал опроса: 1h0m0s
```

## 📝 Тестирование API

### Автоматическое тестирование

```powershell
.\test_api.ps1
```

### Ручное тестирование

#### Health Check
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/health" -Method Get
```

#### Получить все пиры
```powershell
$peers = Invoke-RestMethod -Uri "http://localhost:8080/api/peers" -Method Get
$peers.peers | Format-Table host, port, active, manual_added
```

#### Добавить пир
```powershell
$body = @{
    host = "88.204.157.45"
    port = 19888
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/api/peer" `
  -Method Post `
  -Body $body `
  -ContentType "application/json"
```

#### Добавить несколько пиров
```powershell
$body = @{
    peers = @(
        @{ host = "88.204.157.45"; port = 19888 },
        @{ host = "84.252.157.90"; port = 19888 },
        @{ host = "178.90.103.172"; port = 19888 }
    )
} | ConvertTo-Json -Depth 3

Invoke-RestMethod -Uri "http://localhost:8080/api/peers" `
  -Method Post `
  -Body $body `
  -ContentType "application/json"
```

#### Удалить пир
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/peers/88.204.157.45/19888" -Method Delete
```

## 🔧 Управление Docker на Windows

### Посмотреть запущенные контейнеры
```powershell
docker ps
```

### Посмотреть логи
```powershell
# Логи приложения
docker-compose logs app

# Логи базы данных
docker-compose logs postgres

# Следить за логами в реальном времени
docker-compose logs -f app
```

### Остановить сервис
```powershell
docker-compose down
```

### Перезапустить сервис
```powershell
docker-compose restart
```

### Пересобрать и запустить
```powershell
docker-compose up -d --build
```

### Очистить все данные
```powershell
docker-compose down -v
```

### Подключиться к базе данных
```powershell
docker exec -it orgon-map-db psql -U postgres -d orgon_map
```

## 📊 Полезные PowerShell команды

### Статистика пиров
```powershell
$data = Invoke-RestMethod -Uri "http://localhost:8080/api/peers" -Method Get

Write-Host "Всего пиров: $($data.count)"
Write-Host "Активных: $(($data.peers | Where-Object { $_.active -eq $true }).Count)"
Write-Host "Добавлено вручную: $(($data.peers | Where-Object { $_.manual_added -eq $true }).Count)"
```

### Показать только активные пиры
```powershell
$data = Invoke-RestMethod -Uri "http://localhost:8080/api/peers" -Method Get
$data.peers | Where-Object { $_.active -eq $true } | Format-Table host, port, node_id
```

### Экспорт в CSV
```powershell
$data = Invoke-RestMethod -Uri "http://localhost:8080/api/peers" -Method Get
$data.peers | Export-Csv -Path "peers.csv" -NoTypeInformation -Encoding UTF8
```

### Экспорт в JSON файл
```powershell
$data = Invoke-RestMethod -Uri "http://localhost:8080/api/peers" -Method Get
$data | ConvertTo-Json -Depth 10 | Out-File "peers.json" -Encoding UTF8
```

## 🐛 Решение проблем на Windows

### Docker Desktop не запускается
1. Убедитесь что WSL 2 установлен
2. Включите виртуализацию в BIOS
3. Перезагрузите компьютер

### Порт 8080 уже занят
```powershell
# Найти процесс использующий порт
netstat -ano | findstr :8080

# Убить процесс (замените PID на нужный)
taskkill /PID <PID> /F
```

### Порт 5432 (PostgreSQL) занят
Если у вас уже установлен PostgreSQL:
1. Остановите локальный PostgreSQL
2. Или измените порт в `docker-compose.yml`:
```yaml
ports:
  - "5433:5432"  # Используем 5433 вместо 5432
```

### Ошибка подключения к БД
```powershell
# Проверьте что контейнеры запущены
docker ps

# Проверьте логи БД
docker-compose logs postgres

# Перезапустите PostgreSQL
docker-compose restart postgres
```

### Медленная работа Docker
1. Выделите больше ресурсов в Docker Desktop:
   - Settings → Resources → увеличьте CPU и Memory
2. Перезапустите Docker Desktop

## 🔐 Firewall и антивирус

Если Docker не может подключиться к сети:

1. **Windows Defender Firewall:**
   - Откройте: Control Panel → System and Security → Windows Defender Firewall
   - "Allow an app through firewall"
   - Найдите Docker Desktop и разрешите

2. **Антивирус:**
   - Добавьте Docker Desktop в исключения

## 📱 GUI инструменты

### Postman
1. Скачайте: https://www.postman.com/downloads/
2. Импортируйте коллекцию из `API_EXAMPLES.md`

### DBeaver (для работы с БД)
1. Скачайте: https://dbeaver.io/download/
2. Подключитесь к PostgreSQL:
   - Host: localhost
   - Port: 5432
   - Database: orgon_map
   - Username: postgres
   - Password: postgres

### Docker Desktop Dashboard
1. Откройте Docker Desktop
2. Перейдите в "Containers"
3. Увидите `orgon-map-app` и `orgon-map-db`
4. Можете посмотреть логи, остановить, перезапустить

## 💡 Советы для Windows

1. **Используйте Windows Terminal** - современный терминал с вкладками
2. **PowerShell 7+** - новая версия с улучшенными возможностями
3. **WSL 2** - для лучшей производительности Docker
4. **Git Bash** - альтернатива PowerShell с Unix-подобными командами

## 📚 Дополнительные ресурсы

- [Docker Desktop для Windows](https://docs.docker.com/desktop/windows/)
- [PowerShell документация](https://docs.microsoft.com/en-us/powershell/)
- [WSL 2 установка](https://docs.microsoft.com/en-us/windows/wsl/install)

