.PHONY: help build run test clean docker-build docker-run docker-stop lint fmt vet tidy deps

# Variables
APP_NAME=payment-gateway-router
DOCKER_IMAGE=payment-gateway-router
DOCKER_TAG=latest
PORT=8080

# Colors for output
GREEN  := $(shell tput -Txterm setaf 2)
YELLOW := $(shell tput -Txterm setaf 3)
WHITE  := $(shell tput -Txterm setaf 7)
RESET  := $(shell tput -Txterm sgr0)

## help: Display this help message
help:
	@echo ''
	@echo 'Usage:'
	@echo '  ${YELLOW}make${RESET} ${GREEN}<target>${RESET}'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} { \
		if (/^[a-zA-Z_-]+:.*?##.*$$/) {printf "  ${YELLOW}%-20s${GREEN}%s${RESET}\n", $$1, $$2} \
		else if (/^## .*$$/) {printf "  ${CYAN}%s${RESET}\n", substr($$1,4)} \
		}' $(MAKEFILE_LIST)

## deps: Download Go dependencies
deps:
	@echo "$(GREEN)Downloading dependencies...$(RESET)"
	go mod download

## tidy: Tidy Go dependencies
tidy:
	@echo "$(GREEN)Tidying dependencies...$(RESET)"
	go mod tidy

## build: Build the application
build:
	@echo "$(GREEN)Building $(APP_NAME)...$(RESET)"
	go build -o $(APP_NAME) ./cmd/api

## run: Run the application
run: build
	@echo "$(GREEN)Running $(APP_NAME)...$(RESET)"
	./$(APP_NAME)

## test: Run tests
test:
	@echo "$(GREEN)Running tests...$(RESET)"
	go test -v -race -cover ./...

## test-coverage: Run tests with coverage report
test-coverage:
	@echo "$(GREEN)Running tests with coverage...$(RESET)"
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Coverage report generated: coverage.html$(RESET)"

## lint: Run linter (requires golangci-lint)
lint:
	@echo "$(GREEN)Running linter...$(RESET)"
	golangci-lint run ./...

## fmt: Format Go code
fmt:
	@echo "$(GREEN)Formatting code...$(RESET)"
	go fmt ./...

## vet: Run go vet
vet:
	@echo "$(GREEN)Running go vet...$(RESET)"
	go vet ./...

## clean: Clean build artifacts
clean:
	@echo "$(GREEN)Cleaning...$(RESET)"
	rm -f $(APP_NAME)
	rm -f coverage.out coverage.html
	go clean -cache -testcache

## docker-build: Build Docker image
docker-build:
	@echo "$(GREEN)Building Docker image...$(RESET)"
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

## docker-run: Run Docker container
docker-run:
	@echo "$(GREEN)Running Docker container...$(RESET)"
	docker run -d --name $(APP_NAME) -p $(PORT):8080 $(DOCKER_IMAGE):$(DOCKER_TAG)
	@echo "$(GREEN)Service running at http://localhost:$(PORT)$(RESET)"

## docker-stop: Stop and remove Docker container
docker-stop:
	@echo "$(GREEN)Stopping Docker container...$(RESET)"
	docker stop $(APP_NAME) || true
	docker rm $(APP_NAME) || true

## docker-logs: View Docker container logs
docker-logs:
	docker logs -f $(APP_NAME)

## docker-shell: Open shell in running container
docker-shell:
	docker exec -it $(APP_NAME) /bin/sh

## pprof-heap: Fetch heap profile
pprof-heap:
	@echo "$(GREEN)Fetching heap profile...$(RESET)"
	curl -s http://localhost:$(PORT)/debug/pprof/heap > heap.prof
	go tool pprof heap.prof

## pprof-cpu: Fetch CPU profile (30 seconds)
pprof-cpu:
	@echo "$(GREEN)Fetching CPU profile (30s)...$(RESET)"
	curl -s http://localhost:$(PORT)/debug/pprof/profile?seconds=30 > cpu.prof
	go tool pprof cpu.prof

## pprof-goroutine: Fetch goroutine profile
pprof-goroutine:
	@echo "$(GREEN)Fetching goroutine profile...$(RESET)"
	curl -s http://localhost:$(PORT)/debug/pprof/goroutine > goroutine.prof
	go tool pprof goroutine.prof

## all: Run tests and build
all: test build

## === API Testing Targets ===

## api-health: Check service health
api-health:
	@curl -s http://localhost:$(PORT)/health | jq .

## api-gateway-health: Check gateway health status
api-gateway-health:
	@curl -s http://localhost:$(PORT)/api/v1/health/gateways | jq .

## api-initiate: Initiate a test transaction
api-initiate:
	@curl -s -X POST http://localhost:$(PORT)/api/v1/transactions/initiate \
		-H "Content-Type: application/json" \
		-d '{"order_id":"ORD-$(shell date +%s)","amount":499.00,"payment_instrument":{"type":"card","card_number":"****1234","expiry":"12/25"}}' | jq .

## api-callback-success: Send success callback (generic format)
api-callback-success:
	@curl -s -X POST http://localhost:$(PORT)/api/v1/transactions/callback \
		-H "Content-Type: application/json" \
		-d '{"order_id":"$(ORDER_ID)","status":"success","gateway":"razorpay"}' | jq .

## api-callback-failure: Send failure callback (generic format)
api-callback-failure:
	@curl -s -X POST http://localhost:$(PORT)/api/v1/transactions/callback \
		-H "Content-Type: application/json" \
		-d '{"order_id":"$(ORDER_ID)","status":"failure","gateway":"razorpay","reason":"Customer cancelled"}' | jq .

## api-callback-razorpay: Send Razorpay-format callback
api-callback-razorpay:
	@curl -s -X POST http://localhost:$(PORT)/api/v1/transactions/callback \
		-H "Content-Type: application/json" \
		-H "X-Razorpay-Signature: dummy-signature" \
		-d '{"order_id":"$(ORDER_ID)","payment_id":"pay_123456","status":"captured","amount":49900}' | jq .

## api-callback-payu: Send PayU-format callback
api-callback-payu:
	@curl -s -X POST http://localhost:$(PORT)/api/v1/transactions/callback \
		-H "Content-Type: application/json" \
		-d '{"txnid":"$(ORDER_ID)","status":"success","amount":"499.00","hash":"dummy-hash"}' | jq .

## api-callback-cashfree: Send Cashfree-format callback
api-callback-cashfree:
	@curl -s -X POST http://localhost:$(PORT)/api/v1/transactions/callback \
		-H "Content-Type: application/json" \
		-H "X-Webhook-Signature: dummy-signature" \
		-d '{"orderId":"$(ORDER_ID)","orderStatus":"PAID","txStatus":"SUCCESS","referenceId":"cf_ref_123"}' | jq .

## api-get-order: Get transactions by order ID
api-get-order:
	@curl -s http://localhost:$(PORT)/api/v1/transactions/order/$(ORDER_ID) | jq .

## demo: Run a full demo flow
demo: 
	@echo "$(GREEN)=== Payment Gateway Router Demo ===$(RESET)"
	@echo ""
	@echo "$(YELLOW)1. Checking service health...$(RESET)"
	@curl -s http://localhost:$(PORT)/health | jq .
	@echo ""
	@echo "$(YELLOW)2. Checking gateway health...$(RESET)"
	@curl -s http://localhost:$(PORT)/api/v1/health/gateways | jq .
	@echo ""
	@echo "$(YELLOW)3. Initiating transaction...$(RESET)"
	@ORDER=$$(curl -s -X POST http://localhost:$(PORT)/api/v1/transactions/initiate \
		-H "Content-Type: application/json" \
		-d '{"order_id":"DEMO-'$$RANDOM'","amount":999.00,"payment_instrument":{"type":"card","card_number":"****5678","expiry":"06/26"}}'); \
	echo "$$ORDER" | jq .; \
	ORDER_ID=$$(echo "$$ORDER" | jq -r '.order_id'); \
	echo ""; \
	echo "$(YELLOW)4. Sending success callback for $$ORDER_ID...$(RESET)"; \
	curl -s -X POST http://localhost:$(PORT)/api/v1/transactions/callback \
		-H "Content-Type: application/json" \
		-d "{\"order_id\":\"$$ORDER_ID\",\"status\":\"success\",\"gateway\":\"razorpay\"}" | jq .; \
	echo ""; \
	echo "$(YELLOW)5. Fetching transaction status...$(RESET)"; \
	curl -s http://localhost:$(PORT)/api/v1/transactions/order/$$ORDER_ID | jq .

.DEFAULT_GOAL := help
