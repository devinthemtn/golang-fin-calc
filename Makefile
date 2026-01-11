# GoFinCalc Makefile

.PHONY: build run test clean deps install-deps benchmark help

# Default target
all: build

# Build the application
build:
	go build -o goFinCalc main.go

# Run the application
run: build
	./goFinCalc

# Run tests
test:
	go test -v

# Run benchmarks
benchmark:
	go test -bench=.

# Clean build artifacts
clean:
	rm -f goFinCalc
	go clean

# Download and install dependencies
deps:
	go mod tidy
	go mod download

# Install dependencies (alternative name)
install-deps: deps

# Build for different platforms
build-windows:
	GOOS=windows GOARCH=amd64 go build -o goFinCalc.exe main.go

build-macos:
	GOOS=darwin GOARCH=amd64 go build -o goFinCalc-macos main.go

build-linux:
	GOOS=linux GOARCH=amd64 go build -o goFinCalc-linux main.go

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
	@echo "  build         - Build the application"
	@echo "  run           - Build and run the application"
	@echo "  test          - Run unit tests"
	@echo "  benchmark     - Run performance benchmarks"
	@echo "  clean         - Remove build artifacts"
	@echo "  deps          - Download and install dependencies"
	@echo "  build-windows - Build for Windows"
	@echo "  build-macos   - Build for macOS"
	@echo "  build-linux   - Build for Linux"
	@echo "  build-all     - Build for all platforms"
	@echo "  fmt           - Format Go code"
	@echo "  lint          - Lint code (requires golangci-lint)"
	@echo "  vet           - Run go vet"
	@echo "  check         - Run fmt, vet, and test"
	@echo "  install       - Install to GOPATH/bin"
	@echo "  help          - Show this help message"
