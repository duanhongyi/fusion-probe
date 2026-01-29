.PHONY: build test run clean

APP_NAME = fusion-probe
BUILD_DIR = _dist

build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) cmd/fusion-probe/main.go

test:
	@echo "Running tests..."
	@go test -v ./...
	@echo "Running coverage..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out

run: build
	@echo "Running $(APP_NAME)..."
	@./$(BUILD_DIR)/$(APP_NAME)

clean:
	@echo "Cleaning up..."
	@rm -f $(APP_NAME)
	@rm -f coverage.out
	@rm -rf $(BUILD_DIR)
