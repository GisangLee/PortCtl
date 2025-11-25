# Create build directory if it doesn't exist
if (!(Test-Path -Path "build")) {
    New-Item -ItemType Directory -Path "build" | Out-Null
}

# Windows amd64
Write-Host "Building for Windows (amd64)..."
$Env:GOOS = "windows"
$Env:GOARCH = "amd64"
go build -o build/portctl-windows-amd64.exe main.go

# Linux amd64
Write-Host "Building for Linux (amd64)..."
$Env:GOOS = "linux"
$Env:GOARCH = "amd64"
go build -o build/portctl-linux-amd64 main.go

# macOS amd64 (Intel)
Write-Host "Building for macOS (amd64)..."
$Env:GOOS = "darwin"
$Env:GOARCH = "amd64"
go build -o build/portctl-darwin-amd64 main.go

# macOS arm64 (Apple Silicon)
Write-Host "Building for macOS (arm64)..."
$Env:GOOS = "darwin"
$Env:GOARCH = "arm64"
go build -o build/portctl-darwin-arm64 main.go

# Reset env vars (optional, but good practice in current session)
$Env:GOOS = ""
$Env:GOARCH = ""

Write-Host "Build complete! Artifacts are in the 'build' directory." -ForegroundColor Green
