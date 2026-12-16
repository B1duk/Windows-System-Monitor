
$ErrorActionPreference = "Stop"

$Root = Split-Path -Parent $PSScriptRoot
$Compose = Join-Path $Root "docker\docker-compose.yml"
$ProducerDir = Join-Path $Root "producer"
$ProducerExe = Join-Path $ProducerDir "producer.exe"
$Runtime = Join-Path $Root ".runtime"
$PidFile = Join-Path $Runtime "producer.pid"

New-Item -ItemType Directory -Force -Path $Runtime | Out-Null

$Producer = $null
$PreviousBroker = $env:KAFKA_BROKER

try {
    Write-Host "======================================"
    Write-Host "    WINDOWS SYSTEM MONITOR"
    Write-Host "======================================"

    if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
        throw "Docker not found."
    }

    docker info *> $null
    if ($LASTEXITCODE -ne 0) {
        throw "Docker Desktop is not running."
    }

    if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
        throw "Go not found."
    }

    Write-Host "`n[1/4] Building Producer..."

    Push-Location $ProducerDir
    try {
        go build -o producer.exe .
        if ($LASTEXITCODE -ne 0) {
            throw "Producer build failed."
        }
    }
    finally {
        Pop-Location
    }

    Write-Host "`n[2/4] Building Consumer..."
    docker compose -f $Compose build consumer

    if ($LASTEXITCODE -ne 0) {
        throw "Consumer build failed."
    }

    Write-Host "`n[3/4] Starting Kafka..."
    docker compose -f $Compose up -d kafka

    if ($LASTEXITCODE -ne 0) {
        throw "Kafka startup failed."
    }

    Write-Host "Waiting for Kafka..."

    $Ready = $false

    for ($i = 0; $i -lt 40; $i++) {
        $Health = docker inspect --format '{{.State.Health.Status}}' windows-monitor-kafka 2>$null

        if ($Health -eq "healthy") {
            $Ready = $true
            break
        }

        Start-Sleep -Seconds 2
    }

    if (-not $Ready) {
        throw "Kafka did not become healthy."
    }

    Write-Host "[OK] Kafka is ready."

    Write-Host "`n[4/4] Starting Windows Producer..."

    $env:KAFKA_BROKER = "localhost:9092"

    $Producer = Start-Process `
        -FilePath $ProducerExe `
        -WorkingDirectory $ProducerDir `
        -WindowStyle Hidden `
        -PassThru

    $Producer.Id | Set-Content $PidFile

    Start-Sleep -Seconds 3

    if ($Producer.HasExited) {
        throw "Producer exited unexpectedly."
    }

    Write-Host "[OK] Producer PID: $($Producer.Id)"
    Write-Host "`nStarting interactive Consumer."
    Write-Host "Press Q to exit."

    $existingConsumer = docker ps -aq --filter "name=^windows-monitor-consumer$"

if ($existingConsumer) {
    docker rm -f windows-monitor-consumer | Out-Null
}
    docker compose -f $Compose run --rm --name windows-monitor-consumer consumer

    if ($LASTEXITCODE -ne 0) {
        Write-Warning "Consumer exited with code $LASTEXITCODE."
    }
}
finally {
    Write-Host "`nStopping services..."

    if ($Producer -and -not $Producer.HasExited) {
        Stop-Process -Id $Producer.Id -Force -ErrorAction SilentlyContinue
    }

    Remove-Item $PidFile -Force -ErrorAction SilentlyContinue

    $env:KAFKA_BROKER = $PreviousBroker

    Write-Host "Startup script finished."
}
