# Payment Gateway Router

A high-performance, intelligent payment gateway routing service that distributes transactions across multiple payment gateways (Razorpay, PayU, Cashfree) based on load balancing and real-time health monitoring.

## Features

- **Intelligent Gateway Selection**: Weighted load distribution with configurable percentages
- **Real-time Health Monitoring**: Channel-based actor pattern for thread-safe health tracking
- **Circuit Breaker Pattern**: Automatic gateway disabling when success rate drops below threshold
- **Sliding Window Metrics**: 15-minute rolling window for accurate health calculation
- **Graceful Shutdown**: Proper cleanup of all resources on shutdown
- **Production-Ready Logging**: Structured JSON logging with trace IDs using slog
- **Profiling Support**: Built-in pprof endpoints for performance analysis
- **Multiple Gateway Attempts**: Support for retrying failed orders on different gateways
- **Telemetry Ready**: Hooks for OpenTelemetry integration

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      HTTP Layer (Gin)                        │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │ TraceID MW   │→ │  Logger MW   │→ │ Recovery MW  │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                     Handler Layer                            │
│              (Transaction Initiate/Callback)                 │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                    Service Layer                             │
│  ┌──────────────────────────────────────────────────────┐   │
│  │         Transaction Service (Business Logic)         │   │
│  └──────────────────────────────────────────────────────┘   │
│              ↓                           ↓                   │
│  ┌──────────────────┐       ┌───────────────────────────┐   │
│  │ Gateway Router   │       │   Health Tracker          │   │
│  │ (Load Balance)   │←──────│   (Channel-Based Actor)   │   │
│  └──────────────────┘       └───────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                  Gateway Layer (Mock)                        │
│  ┌──────────┐    ┌──────────┐    ┌──────────┐              │
│  │ Razorpay │    │   PayU   │    │ Cashfree │              │
│  │  (60%)   │    │  (30%)   │    │  (10%)   │              │
│  └──────────┘    └──────────┘    └──────────┘              │
└─────────────────────────────────────────────────────────────┘
```

## Project Structure

```
.
├── cmd/
│   └── api/
│       └── main.go                    # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go                  # Configuration management
│   ├── domain/
│   │   ├── transaction.go             # Transaction entity
│   │   ├── gateway.go                 # Gateway entity & health
│   │   └── errors.go                  # Domain errors
│   ├── handlers/
│   │   └── transaction_handler.go     # HTTP handlers
│   ├── middleware/
│   │   ├── traceid.go                 # Trace ID middleware
│   │   ├── logger.go                  # Logging middleware
│   │   ├── recovery.go                # Panic recovery
│   │   └── pprof.go                   # Profiling endpoints
│   ├── router/
│   │   └── router.go                  # Route configuration
│   ├── services/
│   │   ├── gateway_router.go          # Gateway selection logic
│   │   ├── health_tracker.go          # Health monitoring (channel-based)
│   │   └── transaction_service.go     # Transaction business logic
│   ├── storage/
│   │   └── transaction_store.go       # In-memory storage
│   └── platform/
│       ├── logger/
│       │   ├── logger.go              # Structured logger (slog)
│       │   └── context.go             # Trace ID context helpers
│       └── telemetry/
│           └── telemetry.go           # Telemetry provider interface
├── pkg/
│   ├── gateway/
│   │   ├── gateway.go                 # Gateway interface
│   │   ├── razorpay.go                # Razorpay mock
│   │   ├── payu.go                    # PayU mock
│   │   └── cashfree.go                # Cashfree mock
│   └── models/
│       └── request.go                 # API request/response models
├── Dockerfile                          # Multi-stage Docker build
├── Makefile                           # Build automation
├── go.mod
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.24 or higher
- Docker (optional, for containerization)
- Make (optional, for using Makefile commands)
- jq (optional, for formatted API responses)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd payment-gateway-router
```

2. Download dependencies:
```bash
make deps
# or
go mod download
```

3. Build the application:
```bash
make build
# or
go build -o payment-gateway-router ./cmd/api
```

4. Run the application:
```bash
make run
# or
./payment-gateway-router
```

The service will start on `http://localhost:8080`

### Using Docker

Build and run with Docker:

```bash
# Build Docker image
make docker-build

# Run container
make docker-run

# View logs
make docker-logs

# Stop container
make docker-stop
```

## Quick Testing

### Run Full Demo

The easiest way to test the service is to run the built-in demo:

```bash
make demo
```

This will:
1. Check service health
2. Display gateway health status
3. Initiate a transaction (auto-selects gateway based on weights)
4. Send a success callback
5. Fetch the updated transaction status

### API Testing Commands

```bash
# Check service health
make api-health

# Check gateway health status
make api-gateway-health

# Initiate a new transaction
make api-initiate

# Send callbacks (replace ORDER_ID with actual order ID)
make api-callback-success ORDER_ID=ORD-123
make api-callback-failure ORDER_ID=ORD-123

# Gateway-specific callback formats
make api-callback-razorpay ORDER_ID=ORD-123   # Uses payment_id field
make api-callback-payu ORDER_ID=ORD-123       # Uses txnid field
make api-callback-cashfree ORDER_ID=ORD-123   # Uses orderId (camelCase)

# Get transactions by order ID
make api-get-order ORDER_ID=ORD-123
```

### Testing Multiple Attempts

The service supports multiple payment attempts on the same order:

```bash
# First attempt
curl -X POST http://localhost:8080/api/v1/transactions/initiate \
  -H "Content-Type: application/json" \
  -d '{"order_id":"ORDER-001","amount":500,"payment_instrument":{"type":"card"}}'

# Simulate failure callback
curl -X POST http://localhost:8080/api/v1/transactions/callback \
  -H "Content-Type: application/json" \
  -d '{"order_id":"ORDER-001","status":"failure","gateway":"razorpay","reason":"Payment declined"}'

# Retry (will get attempt_number: 2, may route to different gateway)
curl -X POST http://localhost:8080/api/v1/transactions/initiate \
  -H "Content-Type: application/json" \
  -d '{"order_id":"ORDER-001","amount":500,"payment_instrument":{"type":"card"}}'

# View all attempts
curl http://localhost:8080/api/v1/transactions/order/ORDER-001 | jq .
```

### Testing Gateway-Specific Callbacks

The callback endpoint auto-detects the gateway from payload structure:

```bash
# Razorpay format (detected by payment_id field)
curl -X POST http://localhost:8080/api/v1/transactions/callback \
  -H "Content-Type: application/json" \
  -H "X-Razorpay-Signature: your-signature" \
  -d '{"order_id":"ORD-123","payment_id":"pay_ABC","status":"captured"}'

# PayU format (detected by txnid field)
curl -X POST http://localhost:8080/api/v1/transactions/callback \
  -H "Content-Type: application/json" \
  -d '{"txnid":"ORD-123","status":"success","amount":"500.00","hash":"abc123"}'

# Cashfree format (detected by orderId camelCase)
curl -X POST http://localhost:8080/api/v1/transactions/callback \
  -H "Content-Type: application/json" \
  -H "X-Webhook-Signature: your-signature" \
  -d '{"orderId":"ORD-123","orderStatus":"PAID","txStatus":"SUCCESS"}'

# Generic format (explicit gateway field)
curl -X POST http://localhost:8080/api/v1/transactions/callback \
  -H "Content-Type: application/json" \
  -d '{"order_id":"ORD-123","status":"success","gateway":"razorpay"}'
```

## API Documentation

### Base URL
```
http://localhost:8080/api/v1
```

### Endpoints

#### 1. Health Check
```http
GET /health
```

**Response:**
```json
{
  "status": "ok",
  "service": "payment-gateway-router"
}
```

#### 2. Initiate Transaction
```http
POST /api/v1/transactions/initiate
```

**Request Body:**
```json
{
  "order_id": "ORD123",
  "amount": 499.0,
  "payment_instrument": {
    "type": "card",
    "card_number": "****1234",
    "expiry": "12/25"
  }
}
```

**Response (200 OK):**
```json
{
  "transaction_id": "550e8400-e29b-41d4-a716-446655440000",
  "order_id": "ORD123",
  "amount": 499.0,
  "gateway": "razorpay",
  "status": "pending",
  "created_at": "2024-01-20T10:30:00Z"
}
```

**Error Response (503 Service Unavailable):**
```json
{
  "error": "no_gateway_available",
  "message": "no healthy gateway available",
  "trace_id": "abc-123-def"
}
```

#### 3. Process Callback
```http
POST /api/v1/transactions/callback
```

**Request Body:**
```json
{
  "order_id": "ORD123",
  "status": "success",
  "gateway": "razorpay",
  "reason": ""
}
```

For failure:
```json
{
  "order_id": "ORD123",
  "status": "failure",
  "gateway": "razorpay",
  "reason": "Customer Cancelled"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Callback processed successfully"
}
```

#### 4. Get Transaction by ID
```http
GET /api/v1/transactions/:id
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "order_id": "ORD123",
  "amount": 499.0,
  "status": "success",
  "gateway": "razorpay",
  "payment_instrument": {
    "type": "card",
    "card_number": "****1234",
    "expiry": "12/25"
  },
  "created_at": "2024-01-20T10:30:00Z",
  "updated_at": "2024-01-20T10:31:00Z",
  "attempt_number": 1
}
```

#### 5. Get Transactions by Order ID
```http
GET /api/v1/transactions/order/:order_id
```

**Response:**
```json
{
  "order_id": "ORD123",
  "count": 2,
  "transactions": [...]
}
```

#### 6. Get Gateway Health
```http
GET /api/v1/health/gateways
```

**Response:**
```json
{
  "gateways": {
    "razorpay": {
      "name": "razorpay",
      "is_healthy": true,
      "success_rate": 0.95,
      "total_requests": 100,
      "success_requests": 95,
      "failure_requests": 5
    },
    "payu": {
      "name": "payu",
      "is_healthy": false,
      "success_rate": 0.85,
      "total_requests": 50,
      "success_requests": 42,
      "failure_requests": 8,
      "unhealthy_since": "2024-01-20T10:00:00Z",
      "cooldown_until": "2024-01-20T10:30:00Z"
    },
    "cashfree": {
      "name": "cashfree",
      "is_healthy": true,
      "success_rate": 0.98,
      "total_requests": 30,
      "success_requests": 29,
      "failure_requests": 1
    }
  }
}
```

## Configuration

Gateway configuration is in `internal/config/config.go`:

```go
Gateways: []domain.Gateway{
    {
        Name:             domain.GatewayRazorpay,
        Weight:           60,  // 60% of traffic
        Enabled:          true,
        SuccessThreshold: 0.90,  // 90% success rate required
        WindowDuration:   15 * time.Minute,
        CooldownDuration: 30 * time.Minute,
    },
    // ... other gateways
}
```

## Profiling & Debugging

The service exposes pprof endpoints at `/debug/pprof/`:

```bash
# CPU Profile (30 seconds)
make pprof-cpu

# Heap Profile
make pprof-heap

# Goroutine Profile
make pprof-goroutine

# Or access directly:
curl http://localhost:8080/debug/pprof/
```

Available profiles:
- `/debug/pprof/heap` - Memory allocation
- `/debug/pprof/goroutine` - All goroutines
- `/debug/pprof/profile` - CPU profile
- `/debug/pprof/trace` - Execution trace
- `/debug/pprof/block` - Blocking operations
- `/debug/pprof/mutex` - Mutex contention

## Testing

Run tests:
```bash
make test
```

Run tests with coverage:
```bash
make test-coverage
```

## Design Decisions

### 1. Channel-Based Health Tracker (Actor Pattern)
Instead of using `sync.RWMutex`, we use Go channels with an actor pattern:
- Single goroutine owns all health metrics (no race conditions)
- All updates go through channels (thread-safe by design)
- Scales well under high concurrency
- Easy to test and reason about

### 2. Weighted Random Selection
Gateway selection uses weighted random distribution:
- Simple and effective for load balancing
- No need for complex round-robin state
- Naturally distributes load according to weights

### 3. Sliding Window for Health
15-minute sliding window for accurate health metrics:
- Automatically removes old entries
- Provides recent, relevant health data
- Prevents stale data from affecting decisions

### 4. In-Memory Storage
For this assignment, in-memory storage is used:
- Fast and simple
- Easy to test
- Can be replaced with database (PostgreSQL, MongoDB) in production

### 5. Trace ID Middleware
Every request gets a unique trace ID:
- Injected via middleware
- Attached to context
- Logged with every operation
- Enables distributed tracing

### 6. Auto-Detection of Gateway Callbacks
Single callback endpoint handles all gateway formats:
- **Razorpay**: Detected by `payment_id` field
- **PayU**: Detected by `txnid` field
- **Cashfree**: Detected by `orderId` (camelCase) field
- **Generic**: Falls back to explicit `gateway` field

### 7. Signature Verification
Each gateway has a `VerifySignature` method:
- Reads signature from gateway-specific headers (`X-Razorpay-Signature`, `X-Webhook-Signature`, etc.)
- Currently returns `true` (mock implementation)
- Logs warnings when signatures are missing
- Ready for production HMAC/SHA256 verification

## Makefile Commands

### Build & Run
```bash
make help          # Show all available commands
make deps          # Download dependencies
make build         # Build the application
make run           # Run the application
make test          # Run tests
make test-coverage # Run tests with coverage
make clean         # Clean build artifacts
```

### Docker
```bash
make docker-build  # Build Docker image
make docker-run    # Run in Docker
make docker-stop   # Stop Docker container
make docker-logs   # View container logs
```

### API Testing
```bash
make demo                # Run full demo flow
make api-health          # Check service health
make api-gateway-health  # Check gateway health
make api-initiate        # Initiate a transaction
make api-callback-success ORDER_ID=xxx  # Send success callback
make api-callback-failure ORDER_ID=xxx  # Send failure callback
make api-get-order ORDER_ID=xxx         # Get order transactions
```

### Profiling
```bash
make pprof-cpu       # Fetch CPU profile (30s)
make pprof-heap      # Fetch heap profile
make pprof-goroutine # Fetch goroutine profile
```

## Future Enhancements

- [ ] OpenTelemetry integration for distributed tracing
- [ ] Metrics export (Prometheus)
- [ ] Persistent storage (PostgreSQL/MongoDB)
- [ ] Redis for distributed health tracking
- [ ] Admin API for dynamic configuration
- [ ] Retry logic with exponential backoff
- [ ] Rate limiting per gateway
- [ ] Circuit breaker metrics dashboard
- [x] Gateway-specific callback detection (auto-detects from payload structure)
- [x] Signature verification hooks (dummy implementation ready for production logic)
- [ ] Authentication & authorization

## License

This is a hiring assignment project.

## Author

Kumar Prateek
