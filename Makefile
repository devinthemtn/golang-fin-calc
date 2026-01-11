# GoFinCalc Makefile

.PHONY: build run test clean deps install-deps benchmark help build-dir

# Build directory
BUILD_DIR = Build

# Default target
all: build

# Create build directory
build-dir:
	mkdir -p $(BUILD_DIR)

# Build the application
build: build-dir
	go build -o $(BUILD_DIR)/goFinCalc main.go

# Run the application
run: build
	./$(BUILD_DIR)/goFinCalc

# Run tests
test:
	go test -v

# Run benchmarks
benchmark:
	go test -bench=.

# Clean build artifacts
clean:
	rm -rf $(BUILD_DIR)
	go clean

# Download and install dependencies
deps:
	go mod tidy
	go mod download

# Install dependencies (alternative name)
install-deps: deps

# Build for different platforms (Note: Cross-compilation limitations for GUI apps)
# Fyne GUI applications have CGO dependencies that make cross-compilation challenging
build-windows: build-dir
	@echo "Warning: Cross-compiling Fyne GUI apps may fail due to CGO dependencies"
	@echo "Building for Windows - this may not work on all systems"
	@if ! CGO_ENABLED=1 GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/goFinCalc.exe main.go; then \
		echo "❌ Cross-compilation failed. Try one of these alternatives:"; \
		echo "   1. Build on a Windows machine directly"; \
		echo "   2. Use Docker with Windows build environment"; \
		echo "   3. Use 'make package-windows' (requires fyne CLI)"; \
		exit 1; \
	fi

build-macos: build-dir
	@echo "Warning: Cross-compiling Fyne GUI apps may fail due to CGO dependencies"
	@echo "Building for macOS - this may not work on all systems"
	@if ! CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/goFinCalc-macos main.go; then \
		echo "❌ Cross-compilation failed. Try one of these alternatives:"; \
		echo "   1. Build on a macOS machine directly"; \
		echo "   2. Use Docker with macOS build environment"; \
		echo "   3. Use 'make package-macos' (requires fyne CLI)"; \
		exit 1; \
	fi

build-linux: build-dir
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/goFinCalc-linux main.go

# Build for all platforms (with proper error handling)
build-all: build-linux
	@echo "Building for all platforms..."
	@echo "✅ Linux build completed successfully"
	@make build-macos || echo "⚠️  macOS build failed (see error above)"
	@make build-windows || echo "⚠️  Windows build failed (see error above)"

# Alternative packaging using fyne CLI (recommended for cross-platform builds)
# These targets create proper platform-specific packages with correct icons and metadata
package-windows:
	@echo "📦 Packaging for Windows using fyne package..."
	@if command -v fyne >/dev/null 2>&1; then \
		fyne package -os windows; \
		echo "✅ Windows package created successfully"; \
	else \
		echo "❌ fyne command not found. Install with:"; \
		echo "   go install fyne.io/fyne/v2/cmd/fyne@latest"; \
		exit 1; \
	fi

package-macos:
	@echo "📦 Packaging for macOS using fyne package..."
	@if command -v fyne >/dev/null 2>&1; then \
		fyne package -os darwin; \
		echo "✅ macOS package created successfully"; \
	else \
		echo "❌ fyne command not found. Install with:"; \
		echo "   go install fyne.io/fyne/v2/cmd/fyne@latest"; \
		exit 1; \
	fi

package-linux:
	@echo "📦 Packaging for Linux using fyne package..."
	@if command -v fyne >/dev/null 2>&1; then \
		fyne package -os linux; \
		echo "✅ Linux package created successfully"; \
	else \
		echo "❌ fyne command not found. Install with:"; \
		echo "   go install fyne.io/fyne/v2/cmd/fyne@latest"; \
		exit 1; \
	fi

# Package for all platforms using fyne (recommended approach)
package-all:
	@echo "📦 Creating packages for all platforms..."
	@make package-linux || echo "⚠️  Linux packaging failed"
	@make package-macos || echo "⚠️  macOS packaging failed"
	@make package-windows || echo "⚠️  Windows packaging failed"

# Install fyne CLI tool
install-fyne:
	@echo "🔧 Installing fyne CLI tool..."
	go install fyne.io/fyne/v2/cmd/fyne@latest
	@echo "✅ Fyne CLI installed successfully"

# Create a simple icon if it doesn't exist (for packaging)
create-icon:
	@if [ ! -f Icon.png ]; then \
		echo "🎨 Creating default application icon..."; \
		python3 -c "from PIL import Image, ImageDraw, ImageFont; img = Image.new('RGBA', (256, 256), (0, 100, 200, 255)); draw = ImageDraw.Draw(img); font = ImageFont.load_default(); text = 'FC'; bbox = draw.textbbox((0, 0), text, font=font); x = (256 - (bbox[2] - bbox[0])) // 2; y = (256 - (bbox[3] - bbox[1])) // 2; draw.text((x, y), text, fill='white', font=font); img.save('Icon.png')" 2>/dev/null || \
		echo "⚠️  Could not create icon automatically. Please provide an Icon.png file for packaging."; \
	fi

# Format code
fmt:
	go fmt ./...

# Lint code (requires golangci-lint to be installed)
lint:
	golangci-lint run

# Vet code
vet:
	go vet ./...

# Check code quality
check: fmt vet test

# Install the application to GOPATH/bin
install:
	go install

# Display help
help:
	@echo "🔨 GoFinCalc Build System"
	@echo "=========================="
	@echo ""
	@echo "Basic Commands:"
	@echo "  build         - Build the application (output to $(BUILD_DIR)/)"
	@echo "  run           - Build and run the application"
	@echo "  test          - Run unit tests"
	@echo "  benchmark     - Run performance benchmarks"
	@echo "  clean         - Remove build artifacts ($(BUILD_DIR)/ directory)"
	@echo "  deps          - Download and install dependencies"
	@echo ""
	@echo "Cross-Platform Building (may have limitations):"
	@echo "  build-windows - Build for Windows (cross-compilation may fail)"
	@echo "  build-macos   - Build for macOS (cross-compilation may fail)"
	@echo "  build-linux   - Build for Linux"
	@echo "  build-all     - Attempt to build for all platforms"
	@echo ""
	@echo "Recommended Packaging (creates proper app bundles):"
	@echo "  package-windows - Create Windows package using fyne"
	@echo "  package-macos   - Create macOS app bundle using fyne"
	@echo "  package-linux   - Create Linux package using fyne"
	@echo "  package-all     - Package for all platforms using fyne"
	@echo ""
	@echo "Setup & Utilities:"
	@echo "  install-fyne  - Install fyne CLI tool for packaging"
	@echo "  create-icon   - Create default application icon"
	@echo "  fmt           - Format Go code"
	@echo "  lint          - Lint code (requires golangci-lint)"
	@echo "  vet           - Run go vet"
	@echo "  check         - Run fmt, vet, and test"
	@echo "  install       - Install to GOPATH/bin"
	@echo "  help          - Show this help message"
	@echo ""
	@echo "📝 Notes:"
	@echo "  • For GUI applications, 'fyne package' is recommended over cross-compilation"
	@echo "  • Cross-compilation may fail due to CGO dependencies in Fyne"
	@echo "  • Install fyne CLI first: make install-fyne"
	@echo "  • Ensure Icon.png exists for proper packaging: make create-icon"
