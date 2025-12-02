.PHONY: help build run test docker-build docker-run deploy clean

APP_NAME=ip-tracker-service
VERSION?=latest
REGISTRY?=your-registry.io
IMAGE=$(REGISTRY)/$(APP_NAME):$(VERSION)

help: ## Display this help screen
    @grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
    @echo "Building $(APP_NAME)..."
    @go build -o bin/server cmd/server/main.go

run: ## Run the application locally
    @echo "Running $(APP_NAME)..."
    @go run cmd/server/main.go

test: ## Run tests
    @echo "Running tests..."
    @go test -v -race -coverprofile=coverage.out ./...
    @go tool cover -html=coverage.out -o coverage.html

lint: ## Run linter
    @echo "Running linter..."
    @golangci-lint run ./...

docker-build: ## Build Docker image
    @echo "Building Docker image: $(IMAGE)"
    @docker build -t $(IMAGE) -f deployments/docker/Dockerfile .

docker-run: ## Run Docker container locally
    @echo "Running Docker container..."
    @docker run -p 8080:8080 --rm $(IMAGE)

docker-push: ## Push Docker image to registry
    @echo "Pushing image: $(IMAGE)"
    @docker push $(IMAGE)

deploy: ## Deploy to OpenShift
    @echo "Deploying to OpenShift..."
    @kubectl apply -f deployments/openshift/

deploy-delete: ## Delete deployment from OpenShift
    @echo "Deleting deployment..."
    @kubectl delete -f deployments/openshift/

logs: ## View application logs
    @kubectl logs -f -l app=$(APP_NAME)

clean: ## Clean build artifacts
    @echo "Cleaning..."
    @rm -rf bin/
    @rm -f coverage.out coverage.html

download-geoip: ## Download GeoLite2 database
    @echo "Downloading GeoLite2 database..."
    @mkdir -p data
    @curl -o data/GeoLite2-City.tar.gz "https://download.maxmind.com/app/geoip_download?edition_id=GeoLite2-City&license_key=YOUR_LICENSE_KEY&suffix=tar.gz"
    @tar -xzf data/GeoLite2-City.tar.gz -C data/
    @mv data/GeoLite2-City_*/GeoLite2-City.mmdb data/
    @rm -rf data/GeoLite2-City_* data/GeoLite2-City.tar.gz

.DEFAULT_GOAL := help