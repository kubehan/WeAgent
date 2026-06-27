.PHONY: build run clean dev test lint docker-build docker-run

APP_NAME = weagent
BUILD_DIR = ./build

build:
	@echo "Building $(APP_NAME)..."
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/agent

run: build
	@echo "Starting $(APP_NAME)..."
	./build/$(APP_NAME)

dev:
	@echo "Running $(APP_NAME) in dev mode..."
	go run ./cmd/agent

test:
	@echo "Running tests..."
	go test ./... -v -count=1

lint:
	@echo "Linting..."
	go vet ./...
	test -z "$$(gofmt -l .)" || (echo "Go files need formatting:"; gofmt -l .; exit 1)

clean:
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
	go clean

tidy:
	@echo "Tidying modules..."
	go mod tidy

docker-build:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):latest .

docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 -v $(PWD)/config.yaml:/app/config.yaml $(APP_NAME):latest

frontend-dev:
	@echo "Starting frontend dev server..."
	cd frontend && npm run dev

frontend-build:
	@echo "Building frontend..."
	cd frontend && npm run build

.PHONY: all
all: tidy build
