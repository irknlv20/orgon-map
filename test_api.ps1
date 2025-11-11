# Скрипт для тестирования API на Windows

$ApiUrl = "http://localhost:8080"

Write-Host "=== Тестирование API Orgon Map ===" -ForegroundColor Cyan
Write-Host ""

# Health Check
Write-Host "1. Health Check:" -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$ApiUrl/health" -Method Get
    $response | ConvertTo-Json
} catch {
    Write-Host "Ошибка: $_" -ForegroundColor Red
}
Write-Host ""

# Добавление первого пира (новый роут /api/peer)
Write-Host "2. Добавление первого пира (gate.orgon.space) через /api/peer:" -ForegroundColor Yellow
try {
    $body = @{
        host = "gate.orgon.space"
        port = 80
    } | ConvertTo-Json

    $response = Invoke-RestMethod -Uri "$ApiUrl/api/peer" `
        -Method Post `
        -Body $body `
        -ContentType "application/json"
    
    $response | ConvertTo-Json
} catch {
    Write-Host "Ошибка: $_" -ForegroundColor Red
}
Write-Host ""

# Получение всех пиров
Write-Host "3. Получение всех пиров:" -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$ApiUrl/api/peers" -Method Get
    Write-Host "Всего пиров: $($response.count)" -ForegroundColor Green
    $response.peers | Select-Object host, port, active, manual_added | Format-Table
} catch {
    Write-Host "Ошибка: $_" -ForegroundColor Red
}
Write-Host ""

# Добавление нескольких пиров
Write-Host "4. Добавление нескольких пиров:" -ForegroundColor Yellow
try {
    $body = @{
        peers = @(
            @{ host = "88.204.157.45"; port = 19888 },
            @{ host = "84.252.157.90"; port = 19888 },
            @{ host = "178.90.103.172"; port = 19888 }
        )
    } | ConvertTo-Json -Depth 3

    $response = Invoke-RestMethod -Uri "$ApiUrl/api/peers" `
        -Method Post `
        -Body $body `
        -ContentType "application/json"
    
    $response | ConvertTo-Json
} catch {
    Write-Host "Ошибка: $_" -ForegroundColor Red
}
Write-Host ""

# Получение всех пиров после добавления
Write-Host "5. Все пиры после добавления:" -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$ApiUrl/api/peers" -Method Get
    Write-Host "Всего пиров: $($response.count)" -ForegroundColor Green
    
    # Группировка по статусу
    $active = ($response.peers | Where-Object { $_.active -eq $true }).Count
    $manual = ($response.peers | Where-Object { $_.manual_added -eq $true }).Count
    
    Write-Host "Активных: $active" -ForegroundColor Green
    Write-Host "Добавлено вручную: $manual" -ForegroundColor Green
} catch {
    Write-Host "Ошибка: $_" -ForegroundColor Red
}
Write-Host ""

# Удаление пира (раскомментируйте если нужно)
# Write-Host "6. Удаление пира:" -ForegroundColor Yellow
# try {
#     $response = Invoke-RestMethod -Uri "$ApiUrl/api/peers/88.204.157.45/19888" -Method Delete
#     $response | ConvertTo-Json
# } catch {
#     Write-Host "Ошибка: $_" -ForegroundColor Red
# }
# Write-Host ""

Write-Host "=== Тестирование завершено ===" -ForegroundColor Cyan

