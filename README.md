# Shipping Service - Pack Calculator

A Go-based HTTP API service that calculates optimal pack combinations for shipping orders. The service solves a variant of the coin change problem, optimizing for minimum items shipped and minimum number of packs used.

## Features

- **Optimal Pack Calculation**: Calculates the minimum number of items and packs needed to fulfill an order
- **Flexible Configuration**: Pack sizes can be configured via environment variables or API endpoints
- **RESTful API**: Clean HTTP API with JSON responses
- **Web UI**: Interactive web interface for testing and using the service
- **Docker Support**: Fully containerized for easy deployment
- **Comprehensive Tests**: Unit tests covering standard and edge cases
- **Middleware Support**: CORS and request logging middleware
- **Clean Architecture**: Well-organized code structure with interfaces, handlers, services, and routes

## Problem Statement

Given a set of pack sizes and an order amount, the service calculates the optimal combination of packs following these rules:

1. **Only whole packs can be sent** - Packs cannot be broken open
2. **Minimize total items** - Send the least amount of items to fulfill the order (must be >= order amount)
3. **Minimize number of packs** - Given rule 2, send as few packs as possible

## Architecture

The application follows a clean architecture pattern with clear separation of concerns:

```
shipping-service/
├── cmd/server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── handlers/        # HTTP request handlers
│   ├── middleware/      # HTTP middleware (CORS, logging)
│   ├── models/          # Data models
│   ├── routes/          # Route configuration
│   └── services/         # Business logic (pack calculator)
├── web/                 # Static web UI files
├── Dockerfile           # Container definition
├── docker-compose.yml   # Docker Compose configuration
└── go.mod              # Go module definition
```

## API Endpoints

### Calculate Packs

Calculate optimal pack combination for an order amount.

**POST** `/api/calculate`
```json
{
  "amount": 1200
}
```

**Response:**
```json
{
  "packs": {
    "1000": 1,
    "250": 1
  },
  "total_items": 1250,
  "total_packs": 2
}
```

**GET** `/api/calculate?amount=1200`
- Same functionality as POST, but using query parameter

### Get Pack Sizes

Get current pack sizes configuration.

**GET** `/api/packs`

**Response:**
```json
{
  "sizes": [250, 500, 1000, 2000, 5000]
}
```

### Update Pack Sizes

Update the pack sizes configuration.

**PUT** `/api/packs`
```json
{
  "sizes": [23, 31, 53]
}
```

**Response:**
```json
{
  "sizes": [23, 31, 53]
}
```

## Setup and Installation

### Prerequisites

- Go 1.21 or later
- Docker and Docker Compose (optional, for containerized deployment)

### Local Development

1. **Clone the repository**
   ```bash
   git clone https://github.com/ahmedshakshak/shipping-service
   cd shipping-service
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Build the application** (optional)
   ```bash
   go build -o bin/server ./cmd/server
   ./bin/server
   ```

4. **Run the server**
   ```bash
   go run cmd/server/main.go
   ```

   The server will start on `http://localhost:8080` by default.

5. **Access the web UI**
   Open your browser and navigate to `http://localhost:8080`

### Docker Deployment

1. **Build and run with Docker Compose**
   ```bash
   docker-compose up --build
   ```

2. **Or build and run with Docker**
   ```bash
   docker build -t shipping-service .
   docker run -p 8080:8080 shipping-service
   ```

### Environment Variables

- `PORT`: Server port (default: `8080`)
- `PACK_SIZES`: Comma-separated pack sizes (default: `250,500,1000,2000,5000`)

Example:
```bash
export PORT=3000
export PACK_SIZES=23,31,53
go run cmd/server/main.go
```

## Testing

### Run Unit Tests

```bash
go test ./...
```

### Run Tests with Coverage

```bash
go test -cover ./...
```

### Run Specific Test

```bash
go test -v ./internal/services/... -run TestCalculateOptimalPacks
```

### Test Edge Case

The service includes a test for the edge case:
- Pack sizes: `23, 31, 53`
- Order amount: `500,000`
- Expected result: `{23: 2, 31: 7, 53: 9429}`

Run the edge case test:
```bash
go test -v ./internal/services/... -run "edge_case"
```

## Usage Examples

### Using cURL

**Calculate packs for order of 1200 items:**
```bash
curl -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"amount": 1200}'
```

**Get current pack sizes:**
```bash
curl http://localhost:8080/api/packs
```

**Update pack sizes:**
```bash
curl -X PUT http://localhost:8080/api/packs \
  -H "Content-Type: application/json" \
  -d '{"sizes": [23, 31, 53]}'
```

**Calculate using GET:**
```bash
curl "http://localhost:8080/api/calculate?amount=1200"
```

### Using the Web UI

1. Open `http://localhost:8080` in your browser
2. Enter an order amount in the "Calculate Packs" section
3. Click "Calculate" to see the optimal pack combination
4. Use the "Update Pack Sizes" section to change pack sizes dynamically

## Algorithm

The service uses a dynamic programming approach to solve the optimization problem:

1. **Build a DP table** for amounts from 0 to `orderAmount + maxPackSize`
2. **For each amount**, find the optimal solution by trying all pack sizes
3. **Optimization criteria** (lexicographic):
   - First: Minimize total items (must be >= order amount)
   - Second: Minimize number of packs
4. **Return the best solution** >= order amount

The algorithm ensures:
- Correctness: Always finds a valid solution if one exists
- Optimality: Minimizes items first, then packs
- Efficiency: O(n × m) where n is the order amount and m is the number of pack sizes

## Code Quality

- **Clean Architecture**: Separation of concerns with handlers, services, models, middleware, and routes
- **Interface-Based Design**: Uses interfaces for better testability and flexibility (e.g., `PackCalculatorInterface`)
- **Middleware Support**: Modular HTTP middleware for CORS, logging, and extensibility
- **Error Handling**: Comprehensive error handling throughout the codebase
- **Comments**: Well-documented code with meaningful comments
- **Testing**: Unit tests covering standard cases, edge cases, and error scenarios
- **Best Practices**: Follows Go conventions and best practices

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go                    # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go                  # Configuration management
│   ├── handlers/
│   │   ├── pack_handler.go           # HTTP request handlers
│   │   └── pack_handler_test.go      # Handler tests
│   ├── middleware/
│   │   ├── cors.go                    # CORS middleware
│   │   ├── cors_test.go               # CORS middleware tests
│   │   ├── logging.go                 # Request logging middleware
│   │   └── logging_test.go            # Logging middleware tests
│   ├── models/
│   │   └── pack.go                    # Data models
│   ├── routes/
│   │   └── router.go                  # Route configuration
│   └── services/
│       ├── pack_calculator.go         # Core business logic
│       └── pack_calculator_test.go    # Unit tests
├── web/
│   └── index.html                     # Web UI
├── Dockerfile                         # Docker container definition
├── docker-compose.yml                 # Docker Compose configuration
├── go.mod                             # Go module definition
├── .gitignore                         # Git ignore rules
└── README.md                          # This file
```

## Deployment

### Local Deployment

Simply run the Go binary:
```bash
go run cmd/server/main.go
```

### Docker Deployment

```bash
docker-compose up -d
```

