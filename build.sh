#!/bin/bash

# Create build directory
mkdir -p build

# Windows amd64
echo "Building for Windows (amd64)..."
GOOS=windows GOARCH=amd64 go build -o build/portctl-windows-amd64.exe main.go

# Linux amd64
echo "Building for Linux (amd64)..."
GOOS=linux GOARCH=amd64 go build -o build/portctl-linux-amd64 main.go

# macOS amd64 (Intel)
echo "Building for macOS (amd64)..."
GOOS=darwin GOARCH=amd64 go build -o build/portctl-darwin-amd64 main.go

# macOS arm64 (Apple Silicon)
echo "Building for macOS (arm64)..."
GOOS=darwin GOARCH=arm64 go build -o build/portctl-darwin-arm64 main.go

echo "Build complete! Artifacts are in the 'build' directory."