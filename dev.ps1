<#
.SYNOPSIS
  Argus dev launcher for Windows. Opens infra + all services in separate terminals.

.EXAMPLE
  .\dev.ps1 up         # Build, start Redpanda, open 3 terminals
  .\dev.ps1 reset      # Full reset, then up
  .\dev.ps1 stop       # Stop Docker containers (terminals must be closed manually)
#>

param(
  [Parameter(Position=0)]
  [ValidateSet("up", "reset", "stop", "scenario", "scenario-all", "")]
  [string]$Command = "up"
)

$ErrorActionPreference = "Stop"
$repoRoot = $PSScriptRoot

function Open-Terminal {
  param([string]$Title, [string]$Cmd)
  # Windows Terminal preferred; fall back to PowerShell window
  if (Get-Command wt -ErrorAction SilentlyContinue) {
    Start-Process wt -ArgumentList "-w 0 nt --title `"$Title`" -d `"$repoRoot`" powershell -NoExit -Command `"$Cmd`""
  } else {
    Start-Process powershell -ArgumentList "-NoExit -Command `"cd '$repoRoot'; $Cmd`""
  }
  Start-Sleep -Milliseconds 500  # let WT settle
}

switch ($Command) {
  "stop" {
    Write-Host ">> stopping Docker containers"
    docker compose down
    Write-Host ">> done. Close any open terminals manually."
    return
  }

  "scenario" {
    & "$repoRoot\bin\generate-test-events-kafka.exe" --scenario kafka_deploy
    return
  }

  "scenario-all" {
    Write-Host ">> firing kafka_deploy"
    & "$repoRoot\bin\generate-test-events-kafka.exe" --scenario kafka_deploy
    Write-Host ">> waiting 30s..."
    Start-Sleep 30
    Write-Host ">> firing external_outage"
    & "$repoRoot\bin\generate-test-events-kafka.exe" --scenario external_outage
    Write-Host ">> waiting 30s..."
    Start-Sleep 30
    Write-Host ">> firing infra_failure"
    & "$repoRoot\bin\generate-test-events-kafka.exe" --scenario infra_failure
    Write-Host ">> done"
    return
  }

  "reset" {
    Write-Host ">> full reset: clean data, reset topic, rebuild"
    make reset
    # fall through to up
  }

  Default { # "up" or empty
    Write-Host ">> building binaries"
    make build
    Write-Host ">> starting Redpanda"
    docker compose up -d redpanda
    Start-Sleep 3
  }
}

Write-Host ">> opening service terminals"
Open-Terminal -Title "Argus Consumer" -Cmd ".\bin\argus-consumer.exe"
Open-Terminal -Title "Argus API"      -Cmd ".\bin\argus-api.exe"
Open-Terminal -Title "Argus Connectors" -Cmd ".\bin\argus-connectors.exe"

Write-Host ""
Write-Host "================================================" -ForegroundColor Green
Write-Host " Argus is running."                                -ForegroundColor Green
Write-Host ""
Write-Host " To fire a test incident:    .\dev.ps1 scenario"   -ForegroundColor Cyan
Write-Host " To fire all three:          .\dev.ps1 scenario-all" -ForegroundColor Cyan
Write-Host " To stop everything:         .\dev.ps1 stop"       -ForegroundColor Cyan
Write-Host ""
Write-Host " Frontend: cd argus-ui; npm run dev"               -ForegroundColor Yellow
Write-Host "================================================" -ForegroundColor Green