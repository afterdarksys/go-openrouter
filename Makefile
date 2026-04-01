.PHONY: build run clean test install dev

# Build variables
BINARY_NAME=chatbot
CMD_PATH=./cmd/chatbot
BUILD_FLAGS=-ldflags="-s -w"

# Build the chatbot
build:
	go build -o $(BINARY_NAME) $(CMD_PATH)

# Build with optimizations
build-release:
	go build $(BUILD_FLAGS) -o $(BINARY_NAME) $(CMD_PATH)

# Run the chatbot
run: build
	./$(BINARY_NAME)

# Development mode (rebuild and run)
dev:
	go run $(CMD_PATH)

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)
	rm -f chatbot-*
	go clean

# Run tests
test:
	go test -v ./...

# Install dependencies
deps:
	go mod download
	go mod tidy

# Install to system
install: build-release
	sudo cp $(BINARY_NAME) /usr/local/bin/

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build $(BUILD_FLAGS) -o $(BINARY_NAME)-linux-amd64 $(CMD_PATH)
	GOOS=linux GOARCH=arm64 go build $(BUILD_FLAGS) -o $(BINARY_NAME)-linux-arm64 $(CMD_PATH)
	GOOS=darwin GOARCH=amd64 go build $(BUILD_FLAGS) -o $(BINARY_NAME)-darwin-amd64 $(CMD_PATH)
	GOOS=darwin GOARCH=arm64 go build $(BUILD_FLAGS) -o $(BINARY_NAME)-darwin-arm64 $(CMD_PATH)
	GOOS=windows GOARCH=amd64 go build $(BUILD_FLAGS) -o $(BINARY_NAME)-windows-amd64.exe $(CMD_PATH)

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run ./...

# Help
help:
	@echo "Available targets:"
	@echo "  build         - Build the chatbot binary"
	@echo "  build-release - Build with optimizations"
	@echo "  run           - Build and run the chatbot"
	@echo "  dev           - Run in development mode"
	@echo "  clean         - Remove build artifacts"
	@echo "  test          - Run tests"
	@echo "  deps          - Install/update dependencies"
	@echo "  install       - Install to /usr/local/bin"
	@echo "  build-all     - Build for all platforms"
	@echo "  fmt           - Format code"
	@echo "  lint          - Run linter"
