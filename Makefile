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

# Build for different platforms
build-windows: build-dir
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/goFinCalc.exe main.go

build-macos: build-dir
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/goFinCalc-macos main.go

build-linux: build-dir
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/goFinCalc-linux main.go

# Build for all platforms
build-all: build-windows build-macos build-linux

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
	@echo "Available targets:"
	@echo "  build         - Build the application (output to $(BUILD_DIR)/)"
	@echo "  run           - Build and run the application"
	@echo "  test          - Run unit tests"
	@echo "  benchmark     - Run performance benchmarks"
	@echo "  clean         - Remove build artifacts ($(BUILD_DIR)/ directory)"
	@echo "  deps          - Download and install dependencies"
	@echo "  build-windows - Build for Windows (output to $(BUILD_DIR)/)"
	@echo "  build-macos   - Build for macOS (output to $(BUILD_DIR)/)"
	@echo "  build-linux   - Build for Linux (output to $(BUILD_DIR)/)"
	@echo "  build-all     - Build for all platforms"
	@echo "  fmt           - Format Go code"
	@echo "  lint          - Lint code (requires golangci-lint)"
	@echo "  vet           - Run go vet"
	@echo "  check         - Run fmt, vet, and test"
	@echo "  install       - Install to GOPATH/bin"
	@echo "  help          - Show this help message"
