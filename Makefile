.PHONY: build test run clean docker-build docker-run docker-stop help

# Variables
API_KEY ?= $(shell grep WEATHER_API_KEY .env 2>/dev/null | cut -d '=' -f2)

help:
	@echo "Available targets:"
	@echo "  make build         - Build the application"
	@echo "  make test          - Run tests (requires WEATHER_API_KEY)"
	@echo "  make run           - Run the application locally (requires WEATHER_API_KEY)"
	@echo "  make clean         - Remove build artifacts"
	@echo "  make docker-build  - Build Docker image"
	@echo "  make docker-run    - Run with Docker Compose"
	@echo "  make docker-stop   - Stop Docker containers"
	@echo ""
	@echo "Set WEATHER_API_KEY environment variable or create a .env file"

build:
	go build -o weather-service

test:
	@if [ -z "$(API_KEY)" ] && [ -z "$(WEATHER_API_KEY)" ]; then \
		echo "Error: WEATHER_API_KEY not set"; \
		exit 1; \
	fi
	WEATHER_API_KEY="$(or $(WEATHER_API_KEY),$(API_KEY))" go test -v -cover ./...

run:
	@if [ -z "$(API_KEY)" ] && [ -z "$(WEATHER_API_KEY)" ]; then \
		echo "Error: WEATHER_API_KEY not set"; \
		exit 1; \
	fi
	WEATHER_API_KEY="$(or $(WEATHER_API_KEY),$(API_KEY))" go run main.go

clean:
	rm -f weather-service coverage.out

docker-build:
	docker build -t weather-service:latest .

docker-run:
	docker-compose up --build

docker-stop:
	docker-compose down

docker-test:
	docker-compose exec weather-service sh -c 'go test -v ./...'

