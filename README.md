# ApexLedger

**A high-concurrency, ACID-compliant distributed ledger system.**

ApexLedger is a double-entry accounting engine built in Go. It is designed to handle financial transactions with strict consistency guarantees, preventing race conditions, double-spending, and precision errors.

## Core Features

- **Double-Entry Architecture:** Every transaction is composed of at least two entries (Debit/Credit). The sum of entries for a transaction must always equal zero.
- **ACID Compliance:** Uses PostgreSQL transactions with strict isolation levels.
- **Idempotency:** Built-in mechanisms to handle network retries without duplicating charges.
- **Concurrency Control:** Utilizes `SELECT FOR UPDATE` (Pessimistic Locking) to prevent race conditions on account balances.
- **Audit Trail:** Immutable record of all balance changes.

## Tech Stack

- **Language:** Go (Golang)
- **Database:** PostgreSQL 15
- **Migrations:** golang-migrate
- **Containerization:** Docker & Docker Compose

## Architecture

ApexLedger follows a clean architecture pattern:

1.  **API Layer:** Handles HTTP requests and Idempotency checks.
2.  **Service Layer:** Orchestrates business logic.
3.  **Repository Layer:** Manages DB transactions and row-level locking.

### The "Money Rule"
We do not use floating-point arithmetic. All monetary values are stored as `BigInt` (minor units, e.g., cents).
- `$10.50` -> `1050`
- `$0.01` -> `1`

## Getting Started

### Prerequisites
- Go 1.21+
- Docker & Docker Compose

### Running Locally
1. **Start the Infrastructure:**

   docker-compose up -d

**Run Migrations:**

   make migrate-up

**Start the Server:**

   go run cmd/api/main.go

**Testing:**

   # Run unit tests with race detector
    go test -v -race ./...

### The Environment (`docker-compose.yml`)**
We need a database immediately. We will use a lightweight PostgreSQL container.

**File:** `docker-compose.yml`

version: '3.8'

services:
  postgres:
    container_name: apex_db
    image: postgres:15-alpine
    environment:
      - POSTGRES_USER=apex_user
      - POSTGRES_PASSWORD=apex_password
      - POSTGRES_DB=apex_ledger
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U apex_user -d apex_ledger"]
      interval: 5s
      timeout: 5s
      retries: 5

volumes:
  postgres_data:

## Future Roadmap

ApexLedger is currently a functional MVP. The following features are planned for v2.0 to move towards production readiness:

- [ ] **Auth & Security:** Integrate JWT Authentication middleware.
- [ ] **Rate Limiting:** Use Redis to prevent API spam.
- [ ] **Observability:** Add Prometheus metrics (Latency, Transaction Throughput).
- [ ] **Multi-Currency Support:** Add a Forex conversion layer.
- [ ] **gRPC Interface:** For high-speed inter-service communication.

## Contribution

1. Fork the Project
2. Create your Feature Branch (`git checkout -b feature/`)
3. Commit your Changes (`git commit -m 'Add Feature'`)
4. Push to the Branch (`git push origin feature/`)
5. Open a Pull Request

## License

MIT License


Built with Go, PostgreSQL, and Docker.