# SQL запросы для работы с базой

## 🔌 Подключение к БД

### Docker
```bash
docker exec -it orgon-map-db psql -U postgres -d orgon_map
```

### Локально (Windows)
```powershell
psql -U postgres -d orgon_map
```

### Локально (Linux/Mac)
```bash
psql -U postgres -d orgon_map
```

---

## 📊 Базовые запросы

### Все пиры
```sql
SELECT * FROM peers ORDER BY created_at DESC;
```

### Количество пиров
```sql
SELECT COUNT(*) as total FROM peers;
```

### Только активные пиры
```sql
SELECT host, port, node_id, last_checked 
FROM peers 
WHERE active = true 
ORDER BY last_checked DESC;
```

### Только неактивные пиры
```sql
SELECT host, port, last_checked 
FROM peers 
WHERE active = false 
ORDER BY last_checked DESC;
```

### Пиры добавленные вручную
```sql
SELECT host, port, created_at 
FROM peers 
WHERE manual_added = true 
ORDER BY created_at DESC;
```

### Пиры найденные автоматически
```sql
SELECT host, port, created_at 
FROM peers 
WHERE manual_added = false 
ORDER BY created_at DESC;
```

---

## 📈 Статистика

### Общая статистика
```sql
SELECT 
  COUNT(*) as total_peers,
  COUNT(*) FILTER (WHERE active = true) as active_peers,
  COUNT(*) FILTER (WHERE active = false) as inactive_peers,
  COUNT(*) FILTER (WHERE manual_added = true) as manual_peers,
  COUNT(*) FILTER (WHERE manual_added = false) as discovered_peers
FROM peers;
```

### Статистика по датам
```sql
SELECT 
  DATE(created_at) as date,
  COUNT(*) as peers_added
FROM peers
GROUP BY DATE(created_at)
ORDER BY date DESC;
```

### Последние добавленные пиры (топ 10)
```sql
SELECT host, port, active, manual_added, created_at
FROM peers
ORDER BY created_at DESC
LIMIT 10;
```

### Топ самых "старых" пиров
```sql
SELECT host, port, active, created_at
FROM peers
ORDER BY created_at ASC
LIMIT 10;
```

### Пиры не проверявшиеся давно
```sql
SELECT host, port, last_checked, active
FROM peers
WHERE last_checked IS NOT NULL
ORDER BY last_checked ASC
LIMIT 20;
```

### Пиры никогда не проверявшиеся
```sql
SELECT host, port, created_at
FROM peers
WHERE last_checked IS NULL
ORDER BY created_at DESC;
```

---

## 🔍 Поиск

### Поиск по хосту
```sql
SELECT * FROM peers WHERE host LIKE '%88.204%';
```

### Поиск по порту
```sql
SELECT * FROM peers WHERE port = 19888;
```

### Поиск по node_id
```sql
SELECT * FROM peers WHERE node_id LIKE '%cb622f4f%';
```

### Группировка по портам
```sql
SELECT port, COUNT(*) as count
FROM peers
GROUP BY port
ORDER BY count DESC;
```

### Уникальные node_id
```sql
SELECT DISTINCT node_id, COUNT(*) as peer_count
FROM peers
WHERE node_id IS NOT NULL
GROUP BY node_id
ORDER BY peer_count DESC;
```

---

## ✏️ Обновление данных

### Отметить пир как активный
```sql
UPDATE peers 
SET active = true, updated_at = NOW() 
WHERE host = '88.204.157.45' AND port = 19888;
```

### Отметить пир как неактивный
```sql
UPDATE peers 
SET active = false, updated_at = NOW() 
WHERE host = '88.204.157.45' AND port = 19888;
```

### Обновить time проверки для всех
```sql
UPDATE peers 
SET last_checked = NOW(), updated_at = NOW();
```

### Сбросить флаг manual_added
```sql
UPDATE peers 
SET manual_added = false, updated_at = NOW() 
WHERE host = '88.204.157.45' AND port = 19888;
```

---

## 🗑️ Удаление

### Удалить конкретный пир
```sql
DELETE FROM peers 
WHERE host = '88.204.157.45' AND port = 19888;
```

### Удалить все неактивные пиры
```sql
DELETE FROM peers WHERE active = false;
```

### Удалить пиры не проверявшиеся более недели
```sql
DELETE FROM peers 
WHERE last_checked < NOW() - INTERVAL '7 days';
```

### Удалить все пиры (осторожно!)
```sql
TRUNCATE TABLE peers RESTART IDENTITY;
```

---

## 🔧 Техническое обслуживание

### Информация о таблице
```sql
\d peers
```

### Размер таблицы
```sql
SELECT pg_size_pretty(pg_total_relation_size('peers')) as table_size;
```

### Количество записей и размер
```sql
SELECT 
  COUNT(*) as row_count,
  pg_size_pretty(pg_total_relation_size('peers')) as total_size,
  pg_size_pretty(pg_relation_size('peers')) as table_size,
  pg_size_pretty(pg_total_relation_size('peers') - pg_relation_size('peers')) as indexes_size
FROM peers;
```

### Индексы таблицы
```sql
SELECT 
  indexname,
  indexdef
FROM pg_indexes
WHERE tablename = 'peers';
```

### Вакуум (очистка)
```sql
VACUUM ANALYZE peers;
```

---

## 📤 Экспорт данных

### Экспорт в CSV
```sql
\copy (SELECT * FROM peers) TO 'peers.csv' WITH CSV HEADER;
```

### Экспорт только активных
```sql
\copy (SELECT * FROM peers WHERE active = true) TO 'active_peers.csv' WITH CSV HEADER;
```

### Экспорт статистики
```sql
\copy (
  SELECT 
    DATE(created_at) as date,
    COUNT(*) as total,
    COUNT(*) FILTER (WHERE active = true) as active
  FROM peers
  GROUP BY DATE(created_at)
  ORDER BY date DESC
) TO 'stats.csv' WITH CSV HEADER;
```

---

## 📥 Импорт данных

### Импорт из CSV
```sql
\copy peers(host, port, manual_added) FROM 'peers.csv' WITH CSV HEADER;
```

### Ручное добавление пира
```sql
INSERT INTO peers (host, port, manual_added, created_at, updated_at)
VALUES ('88.204.157.45', 19888, true, NOW(), NOW());
```

### Массовое добавление
```sql
INSERT INTO peers (host, port, manual_added, created_at, updated_at)
VALUES 
  ('88.204.157.45', 19888, true, NOW(), NOW()),
  ('84.252.157.90', 19888, true, NOW(), NOW()),
  ('178.90.103.172', 19888, true, NOW(), NOW())
ON CONFLICT (host, port) DO NOTHING;
```

---

## 🔬 Анализ данных

### Распределение по активности по дням
```sql
SELECT 
  DATE(last_checked) as check_date,
  COUNT(*) as checks_count,
  COUNT(*) FILTER (WHERE active = true) as active_count,
  ROUND(100.0 * COUNT(*) FILTER (WHERE active = true) / COUNT(*), 2) as active_percent
FROM peers
WHERE last_checked IS NOT NULL
GROUP BY DATE(last_checked)
ORDER BY check_date DESC;
```

### Среднее время между проверками
```sql
SELECT 
  host,
  port,
  last_checked,
  updated_at,
  EXTRACT(EPOCH FROM (updated_at - last_checked)) / 3600 as hours_diff
FROM peers
WHERE last_checked IS NOT NULL
ORDER BY hours_diff DESC
LIMIT 20;
```

### Пиры с одинаковым node_id (дубликаты)
```sql
SELECT 
  node_id,
  COUNT(*) as peer_count,
  STRING_AGG(host || ':' || port, ', ') as peers
FROM peers
WHERE node_id IS NOT NULL
GROUP BY node_id
HAVING COUNT(*) > 1
ORDER BY peer_count DESC;
```

### Топ портов
```sql
SELECT 
  port,
  COUNT(*) as usage_count,
  COUNT(*) FILTER (WHERE active = true) as active_count
FROM peers
GROUP BY port
ORDER BY usage_count DESC;
```

---

## 🎯 Полезные представления (Views)

### Создать представление активных пиров
```sql
CREATE OR REPLACE VIEW active_peers AS
SELECT id, host, port, node_id, last_checked
FROM peers
WHERE active = true
ORDER BY last_checked DESC;

-- Использование
SELECT * FROM active_peers;
```

### Создать представление статистики
```sql
CREATE OR REPLACE VIEW peer_stats AS
SELECT 
  COUNT(*) as total,
  COUNT(*) FILTER (WHERE active = true) as active,
  COUNT(*) FILTER (WHERE manual_added = true) as manual,
  MAX(created_at) as last_added,
  MAX(last_checked) as last_check
FROM peers;

-- Использование
SELECT * FROM peer_stats;
```

---

## 🔄 Backup и Restore

### Создать backup
```bash
# Весь backup
docker exec orgon-map-db pg_dump -U postgres orgon_map > backup.sql

# Только данные таблицы peers
docker exec orgon-map-db pg_dump -U postgres -t peers orgon_map > peers_backup.sql
```

### Восстановить backup
```bash
# Восстановить весь backup
docker exec -i orgon-map-db psql -U postgres orgon_map < backup.sql

# Восстановить только peers
docker exec -i orgon-map-db psql -U postgres orgon_map < peers_backup.sql
```

---

## 🛠️ Отладка

### Показать текущие подключения
```sql
SELECT 
  pid,
  usename,
  application_name,
  client_addr,
  state,
  query
FROM pg_stat_activity
WHERE datname = 'orgon_map';
```

### Медленные запросы (если включено логирование)
```sql
SELECT 
  query,
  calls,
  total_time,
  mean_time,
  max_time
FROM pg_stat_statements
WHERE query LIKE '%peers%'
ORDER BY mean_time DESC
LIMIT 10;
```

### Проверить блокировки
```sql
SELECT 
  pid,
  state,
  query,
  wait_event_type,
  wait_event
FROM pg_stat_activity
WHERE datname = 'orgon_map' AND wait_event IS NOT NULL;
```

---

## 💡 Полезные команды psql

```sql
\l          -- Список всех баз данных
\dt         -- Список всех таблиц
\d peers    -- Описание таблицы peers
\di         -- Список индексов
\dv         -- Список представлений
\du         -- Список пользователей
\timing     -- Включить/выключить показ времени выполнения
\x          -- Расширенный вывод (вертикальный)
\q          -- Выйти
```

---

## 🧪 Тестовые данные

### Добавить тестовые данные
```sql
INSERT INTO peers (host, port, active, manual_added, created_at, updated_at)
VALUES 
  ('88.204.157.45', 19888, true, true, NOW(), NOW()),
  ('84.252.157.90', 19888, true, true, NOW(), NOW()),
  ('178.90.103.172', 19888, false, false, NOW() - INTERVAL '1 day', NOW()),
  ('5.35.81.72', 19888, true, false, NOW() - INTERVAL '2 days', NOW()),
  ('185.73.213.3', 19888, false, false, NOW() - INTERVAL '3 days', NOW())
ON CONFLICT (host, port) DO NOTHING;
```

### Сгенерировать случайные тестовые IP
```sql
INSERT INTO peers (host, port, active, manual_added)
SELECT 
  (RANDOM() * 255)::int || '.' || 
  (RANDOM() * 255)::int || '.' || 
  (RANDOM() * 255)::int || '.' || 
  (RANDOM() * 255)::int,
  19888,
  RANDOM() > 0.5,
  false
FROM generate_series(1, 100)
ON CONFLICT (host, port) DO NOTHING;
```

