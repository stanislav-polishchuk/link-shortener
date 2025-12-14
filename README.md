# Link Shortener Service (Go)

A high-performance, scalable URL shortener service built with Go, featuring a custom Snowflake ID generator and Hexagonal Architecture.

## Features

- **7-Character Short Codes**: Guaranteed compact short URLs (e.g., `8Spzkfs`).
- **Custom Snowflake Generator**: 
    - Distributed ID generation without coordination.
    - Optimized for space: Uses **10ms time units** to fit 41-bit IDs into 7 Base62 characters.
    - **K-Sorted**: IDs are roughly time-ordered, making them ideal strictly typed primary keys for databases.
- **Base62 Encoding**: URL-safe encoding for maximum compactness.
- **Hexagonal Architecture**: deeply decoupled domain logic, making the code testable and maintainable.

---

## Architecture

This project follows **Hexagonal Architecture** (also known as Ports and Adapters).

### Why Hexagonal?
1.  **Decoupling**: The core business logic (`internal/core`) is isolated from external concerns like HTTP (transport layer) or Database (storage layer).
2.  **Testability**: We can easily swap the real database with an in-memory mock (as done in this simplified version) without touching business rules.
3.  **Flexibility**: Changing the web framework or switching from InMemory to Postgres/Redis requires changes only in the `adapters` layer.

### Folder Structure
- `cmd/server`: Application entry point. Wires everything up.
- `internal/core`:
    - `domain`: Pure business entities (`Link`, `ClickEvent`).
    - `ports`: Interfaces defining how the core interacts with the outside world (`LinkRepository`, `AnalyticsService`).
    - `services`: Implementation of business use cases (`ShortenerService`).
- `internal/adapters`:
    - `http`: REST API handlers.
    - `storage`: Data storage implementations (InMemory).
- `internal/pkg`: Shared technical utilities (`snowflake`, `base62`).

---

## Getting Started

### Prerequisites

- Go 1.22+

### Configuration

The service uses a `.env` file for configuration.

1.  Copy the example configuration:
    ```bash
    cp .env.example .env
    ```
2.  Adjust values if needed:
    ```bash
    PORT=8080
    BASE_URL=http://localhost:8080
    SNOWFLAKE_NODE_ID=1  # Unique ID (0-7) for this server instance
    ```

### Running the Application

```bash
go run cmd/server/main.go
```

The server will start on port `8080` (or the one defined in `.env`).

---

## Usage

### Create a Short Link
**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://google.com"}'
```

**Response:**
```json
{
  "short_code": "8Spzkfs",
  "short_url": "http://localhost:8080/8Spzkfs"
}
```

### Access a Link
Navigate to `http://localhost:8080/8Spzkfs` in your browser. You will be redirected to the original URL.

### View Stats
```bash
curl http://localhost:8080/api/v1/stats/8Spzkfs
```

---

## Testing

Run the full test suite (Unit + Integration):

```bash
go test ./...
```

To run detailed tests for the Snowflake generator:

```bash
go test -v ./internal/pkg/snowflake
```

---

## Internal Mechanics

### ID Generation Strategy
We use a customized version of the Twitter Snowflake algorithm to produce **int64** IDs that fit into **7 Base62 characters**.

- **Total Bits**: 41
- **Time Component**: 34 bits (10ms resolution). ~5.4 years lifetime from Epoch.
- **Node ID**: 3 bits. Supports up to 8 distributed instances.
- **Sequence**: 4 bits. Supports 16 requests per 10ms per node (~1600 req/sec/node).

Primary Key: The raw `int64` Snowflake ID is used as the internal Primary Key.
