# Build script for ShellForge
#!/bin/bash
set -e

VERSION=${VERSION:-"1.0.0"}
BUILD_TIME=$(date -u '+%Y%m%d%H%M%S')
GO_VERSION=$(go version | awk '{print $3}')
LDFLAGS="-s -w -X main.buildTime=${BUILD_TIME} -X main.goVersion=${GO_VERSION}"

echo "🔨 Building ShellForge v${VERSION}..."
echo "   Go: ${GO_VERSION}"
echo ""

mkdir -p bin

# Build for current platform
echo "⚡ Building for current platform..."
go build -ldflags "${LDFLAGS}" -o bin/shellforge ./cmd/shellforge/
echo "✅ Built: bin/shellforge"

# Cross-compile
echo ""
echo "🌍 Cross-compiling..."

# Linux amd64
echo "  🐧 Linux amd64..."
GOOS=linux GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o bin/shellforge-linux-amd64 ./cmd/shellforge/

# Linux arm64
echo "  🐧 Linux arm64..."
GOOS=linux GOARCH=arm64 go build -ldflags "${LDFLAGS}" -o bin/shellforge-linux-arm64 ./cmd/shellforge/

# macOS amd64
echo "  🍎 macOS amd64..."
GOOS=darwin GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o bin/shellforge-darwin-amd64 ./cmd/shellforge/

# macOS arm64
echo "  🍎 macOS arm64..."
GOOS=darwin GOARCH=arm64 go build -ldflags "${LDFLAGS}" -o bin/shellforge-darwin-arm64 ./cmd/shellforge/

# Windows amd64
echo "  🪟 Windows amd64..."
GOOS=windows GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o bin/shellforge-windows-amd64.exe ./cmd/shellforge/

echo ""
echo "✅ All builds complete!"
ls -lh bin/
