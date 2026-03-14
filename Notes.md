# Go Codebase Analysis & Best Practices

A compilation of learnings from reviewing various Go codebases, focusing on architectural patterns, best practices, and implementation strategies for microservices.

---

## 🏗️ Architecture & Design Patterns

### Q: How do services interact with DAOs and what design patterns are commonly used?

**Service-DAO Interaction Pattern:**
- We define a services struct with the DAO object as a field
- Services are typically structs that hold references to DAOs or repositories as fields
- These references are set during service initialization, often via constructor functions (e.g., NewNotificationService)
- The DAOs themselves encapsulate the logic for interacting with databases (MySQL, Redis, etc.)

**Constructor Injection & Singleton Pattern:**
This is all part of Constructor Injection and singleton pattern usage. DAOs are structs that encapsulate database/cache clients (e.g., Redis client, MySQL DB handle) as fields. When creating an object of a DAO type, we use a `sync.Once` variable's `Do` function to ensure that initialization is done only once.

### Q: What's the typical control flow for initialization in Go applications?

```
main.go -> app.NewApp() -> Initialize all components
```

All the initialization functions are standalone functions. If a function is standalone, then it is basically a part of the package in which it is defined. If a function is a part of a struct, then it can be accessed by creating an object of the struct.

### Q: How do DAOs typically get initialized and accessed?

Each DAO typically has a constructor function (commonly named `NewXxxDao` or `NewXxxRepository`), which:
- Accepts configuration or client/session as arguments
- Initializes the struct with the required dependencies
- Uses `sync.Once` to ensure singleton behavior

For any DAO:
1. Have a struct that has a DAO client
2. Have an interface which has all the methods that the DAO needs to implement
3. Create an object of the DAO struct (within the package so it's accessible to other global or standalone functions)
4. Define all the methods of the interface for the struct (this automatically implements the interface in Go)
5. Have a global method (standalone, belongs to the package) for struct access by other services
6. Call `<package_name>.<global_method>` which initializes the DAO client (Redis, MySQL, or Kafka)

---

## 🔧 Go Language Fundamentals & Patterns

### Q: How does Go compare to Java in terms of structure and patterns?

**Correlation with Java:**
- **Standalone functions** → Static methods
- **Package** → Class
- **Struct** → Class
- **Methods** → Non-static functions

### Q: What are the naming conventions for interfaces and structs in Go?

**Naming Conventions:**
- **Interface**: Normal name + "Dao/Service/Controller" (e.g., `SMSDao`, `NotificationService`)
- **Struct**: InterfaceName + "Impl" (e.g., `MySQLDaoImpl`, `notificationServiceImpl`)
- Have a global constructor method (belongs to the package)
- Have a global getter method (belongs to the package)

### Q: How do Go interfaces work and what makes them unique?

In Go, it doesn't matter if a struct has extra fields (or even extra methods) beyond what the interface specifies.

**How Go Interfaces Work:**
- Interfaces only care about methods
- If a struct has all the methods required by an interface (with the correct signatures), it implements that interface—regardless of any extra fields or methods
- In Go, we don't need to mention inheritance or implementation explicitly

This is called **implicit interface satisfaction** — the compiler checks it for you at compile time. If you write:
```go
var _ SMSDao = (*MySQLDaoImpl)(nil) // compile-time check
```
it will fail to compile if `MySQLDaoImpl` doesn't implement `SMSDao`. A useful pattern to catch missing methods early.

### Q: Can struct methods access global variables within a package?

Yes, a struct method in Go can access global (package-level) variables. Any function or method defined in a package can access all variables declared at the package level, as long as they are in the same package and are not shadowed by local variables.

```go
// Example
package example

var globalCounter int // package-level variable

type MyStruct struct{}

func (m *MyStruct) IncrementGlobal() {
    globalCounter++ // Accessing and modifying the global variable
}
```

### Q: What is sync.Once and when should it be used?

`sync.Once` is used in Go to ensure singleton initialization. When the new app is being initialized, we call the new or constructor method, but when we need a client to create a DAO object, we call the get client method, since the constructor would have already initialized the global object by then.

```go
var (
    once     sync.Once
    instance *MySQLDaoImpl
)

func NewMySQLDao() *MySQLDaoImpl {
    once.Do(func() {
        instance = &MySQLDaoImpl{db: config.GetMySQLClient().DB}
    })
    return instance
}
```

Even if 10 goroutines call `NewMySQLDao()` at the same time, the initialization block runs exactly once. This is thread-safe by design.

---

## 💾 Database Implementation & Patterns

### Q: How is MySQL typically integrated in Go applications using GORM?

**MySQL + GORM Usage:**
GORM is an ORM (Object Relational Mapper) for Go. Instead of writing raw SQL queries, you define Go structs and GORM handles the SQL generation. The DB connection is created at startup via `gorm.Open(...)`, stored in a singleton, and passed into DAOs.

**Key GORM concepts:**

1. **AutoMigrate** — runs at startup and creates/updates tables to match your struct definition. No manual schema creation needed.
```go
db.AutoMigrate(&models.SMSRequest{})
```

2. **Struct tags** — tell GORM how to map struct fields to DB columns:
```go
type SMSRequest struct {
    ID     string `gorm:"column:id;primaryKey"`
    Status string `gorm:"column:status"`
}
```

3. **CRUD operations** — use the DB handle with context:
```go
db.WithContext(ctx).Create(&record)                        // INSERT
db.WithContext(ctx).Where("id = ?", id).First(&record)    // SELECT
db.WithContext(ctx).Model(&SMSRequest{}).Where("id = ?", id).Updates(map[string]interface{}{...}) // UPDATE
```

4. **Parameterized queries** — GORM always uses `?` placeholders internally, so you never risk SQL injection as long as you're not concatenating raw strings into queries.

**Why not raw SQL?**
Raw `database/sql` is fine and sometimes preferred for performance-critical code. GORM is convenient for CRUD-heavy services where you'd otherwise write the same boilerplate SELECT/INSERT/UPDATE over and over. For this service, GORM is a good fit.

### Q: What naming conventions should be followed for database schemas?

**Naming Conventions:**
- Tables: lowercase and underscore separated
- Be careful about verb/tense confusion in naming

### Q: How should models be organized in a Go project?

Models should be divided into different types:
1. **Entity**: Used for defining database schemas (e.g., `SMSRequest` with GORM tags)
2. **Domain**: Used for core business objects or entities
3. **DTO**: Used for transferring data between layers (e.g., `AddSmsEntryInDb`, `UpdateSmsStatusInDb`)
4. **Request**: Represents the structure of incoming API requests (e.g., `SendSms`, `BlacklistRequest`)
5. **Response**: Represents the structure of outgoing API responses

Keeping these separate makes it clear what each struct is used for and prevents leaking DB internals into the API layer.

---

## ⚙️ Configuration Management & Environment Setup

### Q: How should configuration be handled in Go applications?

**Viper Usage:**
We use Viper to read environment variables and process them into a struct. This provides a clean way to manage configuration across different environments.

The flow is:
1. Read `configs/app_config.yml` as a base
2. `v.AutomaticEnv()` — any env var that matches a config key (uppercased) overrides the YAML value
3. `v.Unmarshal(&cfg)` — populates the Go config struct

So `processingMode: "kafka"` in YAML gets overridden by `PROCESSINGMODE=direct` env var at runtime. No code change needed to switch environments.

### Q: What are the benefits of using Docker in Go applications?

**Docker Integration Benefits:**

Without Docker - you need to install everything locally:
```bash
brew install kafka
brew install redis
go install ...
go run main.go
```

With Docker - everything is packaged:
```bash
docker compose up  # Kafka, Redis, MySQL, your app all start together
```

The `docker-compose.yml` defines all services. Each service is a container. They communicate over Docker's internal network using their service names (e.g., the app connects to MySQL at `mysql:3306` not `localhost:3306`). That's why the DSN in docker-compose uses `mysql` as the hostname.

**Healthchecks** in docker-compose matter — MySQL takes a few seconds to be fully ready after the container starts. The `depends_on` with `condition: service_healthy` ensures the app only starts after MySQL is actually accepting connections.

---

## 🚀 Kafka & Message Processing Patterns

### Q: What's a good approach for Kafka payload design?

**Message Processing Philosophy:**
The Kafka payload should contain only the request ID. The consumer is expected to fetch the rest of the details from the different DAOs. This maintains loose coupling and better scalability.

**Kafka Payload Structure:**
```json
{
  "type": "SMS_REQUEST",
  "data": {
    "message_id": "unique-request-uuid"
  }
}
```

Why only the ID? Because if you put the full payload in Kafka, it becomes stale — by the time the consumer processes it, the DB record might have been updated. Fetching from DB on consume always gives you the latest state.

### Q: What is an import cycle and how do you fix it?

**Import Cycle Problem:**
In Go, circular imports are not allowed. The compiler will refuse to build if package A imports package B which imports package A.

In this service, we had:
```
repo → kafka (to publish messages)
kafka → repo (to call HandleSMSFromKafka)
```

This is a cycle. Go will not compile this.

**Solution — Dependency Inversion (SOLID):**
Instead of `kafka` importing `repo`, we defined an interface inside the `kafka` package:

```go
// kafka/kafka.go
type SMSHandler interface {
    HandleSMSFromKafka(ctx context.Context, requestID string) error
}

func (k *KafkaDaoImpl) Consume(handler SMSHandler) {
    // calls handler.HandleSMSFromKafka(...)
}
```

Now `kafka` doesn't import `repo` at all. The `repo` struct implements `SMSHandler` (implicitly, since Go interfaces are satisfied implicitly). In `app.go`, we wire it together:

```go
kafkaDao.Consume(serviceInstance) // serviceInstance satisfies SMSHandler
```

The dependency now flows in one direction only. This is the **Dependency Inversion Principle** — high-level modules (kafka consumer) depend on abstractions (SMSHandler interface), not on concrete implementations (repo package).

Think of it this way: kafka doesn't care *who* handles the message, just that *something* can handle it. By defining the interface in `kafka`, it owns the contract and repo just fulfills it.

### Q: How can you run multiple servers on the same port?

**Server Architecture with CMUX:**
You can have both HTTP and gRPC servers running on the same port using Connection Multiplexing (CMUX):
- A single TCP listener is created on the configured port
- The listener is wrapped with cmux for protocol matching:
  - `grpcListener := mux.Match(cmux.HTTP2())` - Matches HTTP/2 traffic (gRPC)
  - `httpListener := mux.Match(cmux.Any())` - Matches other traffic (HTTP/1.x)

---

## ⚡ Processing Modes — Direct vs Kafka

### Q: What does "config-driven processing mode" mean here?

This service supports two modes for handling an SMS send request, controlled by `processingMode` in `app_config.yml`:

**Kafka mode (default):**
```
POST /v1/sms/send
    → insert record into MySQL (status: Pending)
    → publish request_id to Kafka topic
    → return 200 immediately

[background Kafka consumer]
    → reads request_id from topic
    → fetches full record from MySQL
    → checks blacklist in Redis
    → calls SendMessage (mock/real SMS gateway)
    → updates status in MySQL (Success/Failed)
```

**Direct mode:**
```
POST /v1/sms/send
    → insert record into MySQL (status: Pending)
    → immediately check blacklist, call SendMessage, update status
    → return 200
```

The API contract is identical — same request, same response. Only the backend behavior changes. This is useful for:
- **Kafka mode**: Higher throughput, decoupled, handles spikes, but adds latency
- **Direct mode**: Simpler, synchronous, good for local dev/testing without Kafka

The mode is read from config at startup in `app.go` and passed to the service layer. No handler code changes between modes.

---

## 🚨 Error Handling Patterns

### Q: Why shouldn't we return raw validation errors to the client?

When you use `c.ShouldBindJSON(&req)` in Gin, if validation fails, the error looks like:
```
Key: 'SendSms.Message' Error:Field validation for 'Message' failed on the 'required' tag
```

This is bad to return to the client because:
- It exposes your internal Go struct names (`SendSms`, `Message`)
- It exposes implementation details (which validation library, tag names)
- It's not a useful message for an API consumer

**Custom Error Package:**
We created `internal/apperror/` to centralize all error handling:

```go
// Clean, typed errors
apperror.InvalidRequest("message is required")
apperror.NotFound("request_id")
apperror.Blacklisted()
apperror.Internal() // always returns generic message, never leaks internals
```

All of these serialize to the same predictable JSON shape:
```json
{"error": {"code": "NOT_FOUND", "message": "request_id not found"}}
```

**Validation Error Parsing:**
`FromBindError(err)` checks if the error is a `validator.ValidationErrors` type. If yes, it iterates each field error and builds a clean message:
- `PhoneNumber` (Go field) → `phone_number` (snake_case for the user)
- `required` tag → "is required"
- `min` tag → "must have at least N item(s)"

If the error is something else (bad JSON syntax), it falls back to "Invalid request body". Internal details never leak.

**Rule of thumb:** Internal errors should be logged with full detail (for debugging), but the API response should always be generic enough that it doesn't reveal your infrastructure.

---

## 📝 Logging & Best Practices

### Q: What are the key principles for effective logging in Go applications?

**Good Practices:**
- Try to log specific errors in the service layer
- Log generic errors with the request_id of the failed payload in the Kafka layer
- Maintain a consistent format for all logs - this is good practice and makes it easier for parsing/debugging

### Q: How should context be managed in Go applications?

**Context Management:**
Context should be created directly at the entry point (as top of the chain as possible) and propagated through the application layers.

In Gin handlers, `c.Request.Context()` gives you the request context. Pass this into every service and DAO call. This lets you:
- Cancel all downstream operations when the client disconnects
- Set timeouts (`context.WithTimeout`)
- Carry trace IDs through the call chain

### Q: How can you implement request tracing in Go applications?

**Trace ID Implementation:**
Use middleware to generate a traceID for each incoming request and add it to the headers. You can create a custom logger function wrapper around zerolog to print logs with trace details for better request tracking.

---

## 📊 Structured Logging Architecture Implementation

### Q: What logging utilities should be implemented for enterprise-grade applications?

This project implements enterprise-grade structured logging using **Zerolog** with custom logging utilities for consistent, searchable, and machine-readable logs across all components.

**Logging Utilities (`internal/utils/logger.go`):**

1. **ComponentLogger(component string)** - For general component-level operations without request context
2. **RequestLogger(ctx, component, operation string)** - For request-scoped operations with trace ID propagation
3. **DatabaseLogger(ctx, operation, table, requestID string)** - Specialized for database operations with enhanced context
4. **KafkaLogger(operation, topic string)** - Specialized for Kafka operations with topic context

### Q: What fields should be standardized across all logs?

**Common Structured Fields:**
| Field | Description | Example |
|-------|-------------|---------|
| `component` | System component | `"kafka"`, `"mysql"`, `"service"` |
| `operation` | Action being performed | `"insert"`, `"produce"`, `"send_sms"` |
| `trace_id` | Request tracing ID | `"abc-123-def-456"` |
| `request_id` | SMS request identifier | `"uuid-request-id"` |
| `phone_number` | Target phone number | `"+919999999999"` |
| `level` | Log severity | `"info"`, `"error"`, `"warn"` |
| `time` | Timestamp | `"2024-01-01T10:00:00Z"` |
| `message` | Human-readable message | `"SMS request processed successfully"` |

### Q: How should different log levels be used?

**Log Level Guidelines:**
- **Info Level**: Normal operations, successful actions, service initialization, request processing milestones
- **Error Level**: Operation failures with detailed context, database connection issues, external service failures
- **Warn Level**: Business logic warnings, blacklisted operations, rate limiting, degraded performance
- **Debug Level**: Detailed operation traces, cache hits/misses, internal state changes, performance metrics

---

## 🔄 Project-Specific Implementation Notes

### Q: What are the current tasks and improvements for this SMS notification service?

**Completed:**
- [x] Log correction and generalization across the system
- [x] Service verification - ensure all components are running and building correctly
- [x] MySQL schema — handled automatically by GORM AutoMigrate at startup
- [x] Integrate Redis DAO methods into the service layer
- [x] Implement global config struct for parsing configs (stored in .yml file)
- [x] Organize the README.md documentation
- [x] Use traceId in logs for better tracking
- [x] Config-driven processing mode (direct vs kafka)
- [x] Custom error handling (clean API errors, no internal leakage)

**Future Improvements:**
- [ ] Add unit tests for service layer (mock DAOs using interfaces)
- [ ] Organize Go language learning materials

### Q: What specific architectural decisions were made for this SMS service?

**Core Architecture Components:**
- **API Layer**: HTTP endpoints with Gin framework
- **Message Queue**: Kafka for asynchronous SMS processing
- **Database**: MySQL (GORM) for SMS request storage and tracking
- **Cache**: Redis for phone number blacklisting
- **Containerization**: Docker Compose for service orchestration

**Key Implementation Details:**
- Services are structs that have DAOs as their fields — the service doesn't care about the concrete DAO type, only the interface
- DAOs internally are structs which have different clients as fields (Redis client, MySQL DB handle), through which their methods can access the underlying store
- The `kafka` package defines a `SMSHandler` interface — the service implements it without knowing about it explicitly (Go implicit interfaces)
- Processing mode is read from config at startup and stored in the service struct — both modes share the exact same API contract

### Q: Why are interfaces so important in this codebase?

Interfaces serve three main purposes here:

1. **Testability** — you can swap a real `MySQLDaoImpl` with a mock in tests without changing any service code. The service only depends on the `SMSDao` interface.

2. **Decoupling** — the `kafka` package defines `SMSHandler` and never imports `repo`. This breaks the import cycle and means kafka and repo can evolve independently.

3. **Clarity** — looking at an interface immediately tells you what a component *does*, without needing to read the full implementation. `SMSDao`, `BlacklistDao`, and `NotificationService` are the contracts; the impl structs are just one way to fulfill them.

---

## 📈 Monitoring & Observability Patterns

### Q: How can structured logging support monitoring and alerting?

**Log Aggregation Integration (future options):**
- **Prometheus**: Metrics extraction from structured logs
- **Grafana**: Dashboard creation using log-based metrics
- **Jaeger**: Distributed tracing using trace IDs

Since logs are structured JSON (via zerolog), they can be piped into any log aggregation tool later without changing the application code. The structured fields like `trace_id`, `component`, and `request_id` make filtering straightforward regardless of which tool you use.

**Search Patterns (using any log tool):**
```bash
# Find all errors for a specific request
component:"service" AND request_id:"uuid-456-789" AND level:"error"

# Monitor Kafka operations
component:"kafka" AND operation:"produce"

# Database performance analysis
component:"database" AND table:"sms_requests" AND operation:"insert"

# Trace complete request flow
trace_id:"abc-123-def"
```
