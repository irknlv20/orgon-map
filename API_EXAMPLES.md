# Примеры API запросов

## Health Check

### cURL
```bash
curl http://localhost:8080/health
```

### PowerShell
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/health" -Method Get
```

### HTTPie
```bash
http GET localhost:8080/health
```

---

## Получить все пиры

### cURL
```bash
curl http://localhost:8080/api/peers
```

### cURL (с форматированием)
```bash
curl -s http://localhost:8080/api/peers | jq
```

### PowerShell
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/peers" -Method Get | ConvertTo-Json
```

### HTTPie
```bash
http GET localhost:8080/api/peers
```

---

## Добавить один пир (POST /api/peer)

### cURL
```bash
curl -X POST http://localhost:8080/api/peer \
  -H "Content-Type: application/json" \
  -d '{"host": "gate.orgon.space", "port": 80}'
```

### PowerShell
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

### HTTPie
```bash
http POST localhost:8080/api/peer host="gate.orgon.space" port:=80
```

### JavaScript (fetch)
```javascript
fetch('http://localhost:8080/api/peer', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    host: 'gate.orgon.space',
    port: 80
  })
})
.then(res => res.json())
.then(data => console.log(data));
```

---

## Добавить один пир (старый способ через /api/peers)

### cURL
```bash
curl -X POST http://localhost:8080/api/peers \
  -H "Content-Type: application/json" \
  -d '{"peer": {"host": "gate.orgon.space", "port": 80}}'
```

### PowerShell
```powershell
$body = @{
    peer = @{
        host = "gate.orgon.space"
        port = 80
    }
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/api/peers" `
  -Method Post `
  -Body $body `
  -ContentType "application/json"
```

### HTTPie
```bash
http POST localhost:8080/api/peers peer:='{"host":"gate.orgon.space","port":80}'
```

### JavaScript (fetch)
```javascript
fetch('http://localhost:8080/api/peers', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    peer: {
      host: 'gate.orgon.space',
      port: 80
    }
  })
})
.then(res => res.json())
.then(data => console.log(data));
```

---

## Добавить несколько пиров

### cURL
```bash
curl -X POST http://localhost:8080/api/peers \
  -H "Content-Type: application/json" \
  -d '{
    "peers": [
      {"host": "88.204.157.45", "port": 19888},
      {"host": "84.252.157.90", "port": 19888},
      {"host": "178.90.103.172", "port": 19888},
      {"host": "5.35.81.72", "port": 19888},
      {"host": "185.73.213.3", "port": 19888}
    ]
  }'
```

### PowerShell
```powershell
$body = @{
    peers = @(
        @{ host = "88.204.157.45"; port = 19888 },
        @{ host = "84.252.157.90"; port = 19888 },
        @{ host = "178.90.103.172"; port = 19888 },
        @{ host = "5.35.81.72"; port = 19888 },
        @{ host = "185.73.213.3"; port = 19888 }
    )
} | ConvertTo-Json -Depth 3

Invoke-RestMethod -Uri "http://localhost:8080/api/peers" `
  -Method Post `
  -Body $body `
  -ContentType "application/json"
```

### HTTPie
```bash
http POST localhost:8080/api/peers peers:='[
  {"host":"88.204.157.45","port":19888},
  {"host":"84.252.157.90","port":19888},
  {"host":"178.90.103.172","port":19888}
]'
```

---

## Удалить пир

### cURL
```bash
curl -X DELETE http://localhost:8080/api/peers/88.204.157.45/19888
```

### PowerShell
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/peers/88.204.157.45/19888" -Method Delete
```

### HTTPie
```bash
http DELETE localhost:8080/api/peers/88.204.157.45/19888
```

---

## Продвинутые запросы с jq

### Получить только количество пиров
```bash
curl -s http://localhost:8080/api/peers | jq '.count'
```

### Получить только активные пиры
```bash
curl -s http://localhost:8080/api/peers | jq '.peers[] | select(.active == true)'
```

### Получить только хосты активных пиров
```bash
curl -s http://localhost:8080/api/peers | jq '.peers[] | select(.active == true) | .host'
```

### Получить пиры добавленные вручную
```bash
curl -s http://localhost:8080/api/peers | jq '.peers[] | select(.manual_added == true)'
```

### Получить топ 10 последних пиров
```bash
curl -s http://localhost:8080/api/peers | jq '.peers[:10]'
```

### Получить список host:port всех пиров
```bash
curl -s http://localhost:8080/api/peers | jq -r '.peers[] | "\(.host):\(.port)"'
```

### Статистика
```bash
curl -s http://localhost:8080/api/peers | jq '{
  total: .count,
  active: [.peers[] | select(.active == true)] | length,
  manual: [.peers[] | select(.manual_added == true)] | length
}'
```

---

## Python примеры

### Получить все пиры
```python
import requests

response = requests.get('http://localhost:8080/api/peers')
data = response.json()

print(f"Всего пиров: {data['count']}")
for peer in data['peers']:
    print(f"{peer['host']}:{peer['port']} - Active: {peer['active']}")
```

### Добавить пир
```python
import requests

peer_data = {
    'peer': {
        'host': 'gate.orgon.space',
        'port': 80
    }
}

response = requests.post('http://localhost:8080/api/peers', json=peer_data)
print(response.json())
```

### Добавить несколько пиров
```python
import requests

peers_data = {
    'peers': [
        {'host': '88.204.157.45', 'port': 19888},
        {'host': '84.252.157.90', 'port': 19888},
        {'host': '178.90.103.172', 'port': 19888}
    ]
}

response = requests.post('http://localhost:8080/api/peers', json=peers_data)
print(response.json())
```

### Удалить пир
```python
import requests

host = '88.204.157.45'
port = 19888

response = requests.delete(f'http://localhost:8080/api/peers/{host}/{port}')
print(response.json())
```

---

## Postman Collection

```json
{
  "info": {
    "name": "Orgon Map API",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "item": [
    {
      "name": "Health Check",
      "request": {
        "method": "GET",
        "header": [],
        "url": "http://localhost:8080/health"
      }
    },
    {
      "name": "Get All Peers",
      "request": {
        "method": "GET",
        "header": [],
        "url": "http://localhost:8080/api/peers"
      }
    },
    {
      "name": "Add Peer",
      "request": {
        "method": "POST",
        "header": [
          {
            "key": "Content-Type",
            "value": "application/json"
          }
        ],
        "body": {
          "mode": "raw",
          "raw": "{\n  \"peer\": {\n    \"host\": \"gate.orgon.space\",\n    \"port\": 80\n  }\n}"
        },
        "url": "http://localhost:8080/api/peers"
      }
    },
    {
      "name": "Add Multiple Peers",
      "request": {
        "method": "POST",
        "header": [
          {
            "key": "Content-Type",
            "value": "application/json"
          }
        ],
        "body": {
          "mode": "raw",
          "raw": "{\n  \"peers\": [\n    {\"host\": \"88.204.157.45\", \"port\": 19888},\n    {\"host\": \"84.252.157.90\", \"port\": 19888}\n  ]\n}"
        },
        "url": "http://localhost:8080/api/peers"
      }
    },
    {
      "name": "Delete Peer",
      "request": {
        "method": "DELETE",
        "header": [],
        "url": "http://localhost:8080/api/peers/88.204.157.45/19888"
      }
    }
  ]
}
```

Сохраните это в файл `orgon-map.postman_collection.json` и импортируйте в Postman.

