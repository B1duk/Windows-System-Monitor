
$ErrorActionPreference = "Continue"

$Root = Split-Path -Parent $PSScriptRoot

$Compose = Join-Path $Root "docker\docker-compose.yml"
$Runtime = Join-Path $Root ".runtime"
$PidFile = Join-Path $Runtime "producer.pid"

Write-Host "======================================"
Write-Host "    STOP WINDOWS SYSTEM MONITOR"
Write-Host "======================================"

# Останавливаем Consumer
docker stop windows-monitor-consumer 2>$null | Out-Null

# Останавливаем Producer
if (Test-Path $PidFile) {
    $ProcessId = [int](Get-Content $PidFile -Raw).Trim()

    $Process = Get-Process -Id $ProcessId -ErrorAction SilentlyContinue

    if ($Process) {
        Write-Host "Остановка Producer PID $ProcessId..."
        Stop-Process -Id $ProcessId -Force
    }

    Remove-Item $PidFile -Force
}

# Останавливаем Kafka
Write-Host "Остановка Kafka..."

docker compose -f $Compose down

Write-Host "`nWindows System Monitor остановлен."
