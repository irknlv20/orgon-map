#!/bin/bash

# Скрипт для тестирования API

API_URL="http://localhost:8080"

echo "=== Тестирование API Orgon Map ==="
echo ""

# Health check
echo "1. Health Check:"
curl -s $API_URL/health | jq
echo ""
echo ""

# Добавление первого пира (gate.orgon.space) через новый роут /api/peer
echo "2. Добавление первого пира (gate.orgon.space) через /api/peer:"
curl -s -X POST $API_URL/api/peer \
  -H "Content-Type: application/json" \
  -d '{"host": "gate.orgon.space", "port": 80}' | jq
echo ""
echo ""

# Получение всех пиров
echo "3. Получение всех пиров:"
curl -s $API_URL/api/peers | jq
echo ""
echo ""

# Добавление нескольких пиров
echo "4. Добавление нескольких пиров:"
curl -s -X POST $API_URL/api/peers \
  -H "Content-Type: application/json" \
  -d '{
    "peers": [
      {"host": "88.204.157.45", "port": 19888},
      {"host": "84.252.157.90", "port": 19888},
      {"host": "178.90.103.172", "port": 19888}
    ]
  }' | jq
echo ""
echo ""

# Получение всех пиров после добавления
echo "5. Все пиры после добавления:"
curl -s $API_URL/api/peers | jq '.count'
echo ""
echo ""

# Удаление пира (раскомментируйте если нужно)
# echo "6. Удаление пира:"
# curl -s -X DELETE $API_URL/api/peers/88.204.157.45/19888 | jq
# echo ""

echo "=== Тестирование завершено ==="

