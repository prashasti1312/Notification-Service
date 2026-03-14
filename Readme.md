# Notification Service

A Go-based SMS notification service with support for both synchronous and Kafka-based asynchronous processing, MySQL persistence, Redis blacklisting, and Bearer token authentication.

## Architecture

- **API Layer**: Gin HTTP framework with authentication and distributed tracing middleware
- **Processing Modes**: Config-driven — send SMS directly (synchronous) or via Kafka consumer (asynchronous)
- **Database**: MySQL (GORM) — auto-migrates schema on startup
- **Cache**: Redis — phone number blacklisting
- **Message Queue**: Kafka — async SMS processing (used when `processingMode: kafka`)
- **Containerization**: Docker Compose for full local setup

## Project Structure

```
├── cmd/                    # Entry point
├── config/                 # Infrastructure initialization (MySQL, Redis, Kafka)
├── configs/
│   └── app_config.yml      # Application configuration
├── dao/                    # Data Access Objects (MySQL, Redis)
├── internal/
│   ├── apperror/           # Custom error types and validation parser
│   ├── app/                # App wiring (dependency injection)
│   ├── handlers/           # HTTP handlers
│   ├── middlewares/        # Auth and trace middlewares
│   ├── models/             # Request/response/DB models
│   ├── repo/               # Service layer (business logic)
│   ├── routes/             # Route definitions
│   └── utils/              # Structured logger helpers
├── kafka/                  # Kafka producer/consumer
├── Dockerfile
└── docker-compose.yml
```

## Prerequisites

- Go 1.24+
- Docker & Docker Compose

## Running Locally

### Option A — Full Docker (recommended)

Runs MySQL, Redis, Kafka, Zookeeper, and the Go service together.

```bash
docker compose up --build
```

The app is ready when you see `Application initialized` in the logs.

### Option B — Infra via Docker, app locally

```bash
# Start infrastructure only
docker compose up zookeeper kafka mysql redis -d

# Wait ~10s for MySQL and Kafka to be ready, then start the app
go run ./cmd/main.go
```

The service starts on `http://localhost:3333`. MySQL schema is created automatically on startup.

## Configuration

All config lives in `configs/app_config.yml`. Every value can be overridden with an environment variable (Viper `AutomaticEnv`).

```yaml
kafka:
  bootStrapServers: "localhost:9092"
  groupId: "notification-group"
  autoOffsetReset: "earliest"

redis:
  addr: "localhost:6379"
  db: 0
  pwd: ""

mysql:
  dsn: "root:password@tcp(localhost:3306)/notificationservice?charset=utf8mb4&parseTime=True&loc=Local"

# Bearer token for API auth. Override via AUTHTOKEN env var.
authToken: "password123"

# "kafka"  → insert to DB, publish to Kafka, consumer sends SMS (default)
# "direct" → insert to DB, send SMS synchronously in the same request
processingMode: "kafka"
```

### Switching processing mode at runtime

```bash
PROCESSINGMODE=direct go run ./cmd/main.go
```

## API Reference

All `/v1/*` endpoints require:
```
Authorization: Bearer <authToken>
```

### Health

| Method | Path | Auth |
|--------|------|------|
| GET | `/health` | No |

```bash
curl http://localhost:3333/health
# {"status":"up"}
```

### SMS

| Method | Path | Description |
|--------|------|-------------|
| POST | `/v1/sms/send` | Send an SMS |
| GET | `/v1/sms/:request_id` | Get SMS details |

#### Send SMS

```bash
curl -X POST http://localhost:3333/v1/sms/send \
  -H "Authorization: Bearer password123" \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+919999999999", "message": "Your OTP is 1234"}'
```

Success `200`:
```json
{"data": {"requestId": "abc-uuid", "comments": "Successfully Queued"}}
```

Blacklisted number `400`:
```json
{"error": {"code": "BLACKLISTED", "message": "Phone number is blacklisted"}}
```

Missing field `400`:
```json
{"error": {"code": "INVALID_REQUEST", "message": "message is required"}}
```

#### Get SMS Details

```bash
curl http://localhost:3333/v1/sms/<request_id> \
  -H "Authorization: Bearer password123"
```

Success `200`:
```json
{
  "data": {
    "id": "abc-uuid",
    "phone_number": "+919999999999",
    "message": "Your OTP is 1234",
    "status": "Success",
    "failure_code": "",
    "failure_comments": "",
    "created_at": "...",
    "updated_at": "..."
  }
}
```

Not found `404`:
```json
{"error": {"code": "NOT_FOUND", "message": "request_id not found"}}
```

### Blacklist

| Method | Path | Description |
|--------|------|-------------|
| GET | `/v1/blacklist` | List all blacklisted numbers |
| POST | `/v1/blacklist` | Add numbers to blacklist |
| DELETE | `/v1/blacklist` | Remove numbers from blacklist |

#### Add to Blacklist

```bash
curl -X POST http://localhost:3333/v1/blacklist \
  -H "Authorization: Bearer password123" \
  -H "Content-Type: application/json" \
  -d '{"phone_numbers": ["+919999999999", "+918888888888"]}'
```

```json
{"data": "Successfully blacklisted"}
```

#### Remove from Blacklist

```bash
curl -X DELETE http://localhost:3333/v1/blacklist \
  -H "Authorization: Bearer password123" \
  -H "Content-Type: application/json" \
  -d '{"phone_numbers": ["+919999999999"]}'
```

```json
{"data": "Successfully whitelisted"}
```

#### Get All Blacklisted Numbers

```bash
curl http://localhost:3333/v1/blacklist \
  -H "Authorization: Bearer password123"
```

```json
{"data": ["+919999999999", "+918888888888"]}
```

## Error Response Format

All errors follow a consistent structure — internal details are never exposed:

```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable message"
  }
}
```

| Code | HTTP Status | When |
|------|------------|------|
| `INVALID_REQUEST` | 400 | Missing/invalid request fields |
| `BLACKLISTED` | 400 | Phone number is blacklisted |
| `NOT_FOUND` | 404 | Resource does not exist |
| `INTERNAL_ERROR` | 500 | Unexpected server error |
| — | 401 | Missing or invalid auth token |

## Troubleshooting

**Service won't start:**
- Ensure Docker services are running: `docker compose ps`
- Check port conflicts: `3333` (app), `3306` (MySQL), `6379` (Redis), `9092` (Kafka)

**MySQL connection errors:**
- Wait a few more seconds after `docker compose up` — MySQL takes ~15s to be ready
- Verify: `docker compose logs mysql`

**Kafka issues:**
- Check logs: `docker compose logs kafka`
- In `direct` mode, Kafka is not required

**Check data in MySQL:**
```bash
docker exec -it mysql mysql -u root -ppassword notificationservice -e "SELECT id, phone_number, status FROM sms_requests;"
```
