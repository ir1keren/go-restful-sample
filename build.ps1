# Build script for Windows PowerShell
# Alternative to Makefile for Windows users

param(
    [Parameter(Position=0)]
    [string]$Command = "help"
)

$BinaryName = "server"
$MainPath = "./cmd/server"

function Show-Help {
    Write-Host "Available commands:" -ForegroundColor Cyan
    Write-Host "  help           - Display this help screen"
    Write-Host "  deps           - Download dependencies"
    Write-Host "  build          - Build the binary"
    Write-Host "  run            - Run the application"
    Write-Host "  test           - Run tests"
    Write-Host "  test-coverage  - Run tests with coverage report"
    Write-Host "  vet            - Run go vet"
    Write-Host "  lint           - Run golangci-lint (requires golangci-lint)"
    Write-Host "  fmt            - Format code"
    Write-Host "  clean          - Clean build artifacts"
    Write-Host "  integration    - Run integration tests"
    Write-Host "  bench          - Run benchmarks"
    Write-Host "  all            - Run all checks and build"
    Write-Host ""
    Write-Host "Usage: .\build.ps1 <command>" -ForegroundColor Yellow
}

function Install-Deps {
    Write-Host "Downloading dependencies..." -ForegroundColor Green
    go mod download
    go mod tidy
}

function Build-Binary {
    Write-Host "Building $BinaryName..." -ForegroundColor Green
    go build -o "bin/$BinaryName.exe" $MainPath
    if ($LASTEXITCODE -eq 0) {
        Write-Host "Build successful! Binary: bin/$BinaryName.exe" -ForegroundColor Green
    }
}

function Run-App {
    Write-Host "Running application..." -ForegroundColor Green
    go run $MainPath
}

function Run-Tests {
    Write-Host "Running tests..." -ForegroundColor Green
    go test -v -race -coverprofile=coverage.out ./...
    if ($LASTEXITCODE -eq 0) {
        go tool cover -func coverage.out
    }
}

function Run-TestCoverage {
    Write-Host "Running tests with coverage..." -ForegroundColor Green
    go test -v -race -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out -o coverage.html
    Write-Host "Coverage report generated: coverage.html" -ForegroundColor Green
}

function Run-Vet {
    Write-Host "Running go vet..." -ForegroundColor Green
    go vet ./...
}

function Run-Lint {
    Write-Host "Running linter..." -ForegroundColor Green
    $hasLinter = Get-Command golangci-lint -ErrorAction SilentlyContinue
    if ($hasLinter) {
        golangci-lint run --timeout=5m
    } else {
        Write-Host "golangci-lint not installed. Install from https://golangci-lint.run/usage/install/" -ForegroundColor Yellow
    }
}

function Format-Code {
    Write-Host "Formatting code..." -ForegroundColor Green
    go fmt ./...
}

function Clean-Artifacts {
    Write-Host "Cleaning..." -ForegroundColor Green
    Remove-Item -Recurse -Force bin -ErrorAction SilentlyContinue
    Remove-Item -Force coverage.out -ErrorAction SilentlyContinue
    Remove-Item -Force coverage.html -ErrorAction SilentlyContinue
}

function Run-Integration {
    Write-Host "Running integration tests..." -ForegroundColor Green
    go test -v -tags=integration ./tests/...
}

function Run-Bench {
    Write-Host "Running benchmarks..." -ForegroundColor Green
    go test -bench=. -benchmem ./...
}

function Run-All {
    Clean-Artifacts
    Install-Deps
    Run-Vet
    Run-Lint
    Run-Tests
    Build-Binary
}

# Main command dispatcher
switch ($Command.ToLower()) {
    "help" { Show-Help }
    "deps" { Install-Deps }
    "build" { Build-Binary }
    "run" { Run-App }
    "test" { Run-Tests }
    "test-coverage" { Run-TestCoverage }
    "vet" { Run-Vet }
    "lint" { Run-Lint }
    "fmt" { Format-Code }
    "clean" { Clean-Artifacts }
    "integration" { Run-Integration }
    "bench" { Run-Bench }
    "all" { Run-All }
    default {
        Write-Host "Unknown command: $Command" -ForegroundColor Red
        Show-Help
    }
}
