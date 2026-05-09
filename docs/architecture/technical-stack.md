# Technical Stack — Implementation Guide

A reference for replicating this monorepo's architecture in a new project. Each section describes what the technology is and the exact pattern used here.

---

## Table of Contents

1. [Project Structure](#1-project-structure)
2. [Service Bootstrap / Registration](#2-service-bootstrap--registration)
3. [gRPC Server Setup](#3-grpc-server-setup)
4. [gRPC-Gateway (HTTP Bridge)](#4-grpc-gateway-http-bridge)
5. [PostgreSQL / pgx](#5-postgresql--pgx)
6. [sqlc — Type-safe SQL](#6-sqlc--type-safe-sql)
7. [NATS JetStream](#7-nats-jetstream)
8. [Kafka](#8-kafka)
9. [Authentication & RBAC](#9-authentication--rbac)
10. [Config Loading (Three-Tier)](#10-config-loading-three-tier)
11. [Error Handling](#11-error-handling)
12. [Mock Generation](#12-mock-generation)
13. [BDD Testing (Godog)](#13-bdd-testing-godog)
14. [Unit Testing](#14-unit-testing)
15. [Database Migrations](#15-database-migrations)
16. [Observability (OpenTelemetry)](#16-observability-opentelemetry)
17. [Redis](#17-redis)
18. [Linting](#18-linting)
19. [Protobuf / buf](#19-protobuf--buf)
20. [Local Docker Compose Stack](#20-local-docker-compose-stack)
21. [Kubernetes / Helm](#21-kubernetes--helm)
22. [Key Dependencies (go.mod)](#22-key-dependencies-gomod)

---

## 1. Project Structure

**What it is:** A Go monorepo where every service compiles into one binary. Services are domain packages that self-register at startup via `init()`.

```
backend/
├── cmd/
│   └── server/
│       ├── main.go                # Blank imports trigger service init()
│       └── {service}/
│           ├── gserver.go         # Service registration + gRPC/HTTP setup
│           ├── auth.go            # RBAC declarations for every endpoint
│           └── set_up.go          # Dependency wiring
├── internal/
│   ├── golibs/                    # 66 shared utility packages
│   │   ├── bootstrap/             # Service lifecycle framework
│   │   ├── database/              # pgx helpers + DBTrace wrapper
│   │   ├── interceptors/          # gRPC interceptors + telemetry
│   │   ├── configs/               # Three-tier config loader
│   │   ├── errorx/                # Error → gRPC status mapping
│   │   └── nats/                  # JetStream helpers
│   └── {service}/
│       ├── configurations/        # Service Config struct
│       ├── entities/              # Domain models
│       ├── repositories/          # Data access layer
│       └── services/              # Business logic
│       └── v2/modules/{module}/   # Newer module layout (repo/usecase/transport)
├── proto/{service}/               # Protobuf definitions
├── pkg/manabuf/                   # Generated Go protobuf code
├── migrations/{service}/          # golang-migrate SQL files
├── features/                      # Godog BDD scenarios
├── mock/                          # Generated mocks
└── deployments/helm/              # Helm charts
```

---

## 2. Service Bootstrap / Registration

**What it is:** A fluent builder framework (`internal/golibs/bootstrap/`) that handles service lifecycle — config loading, dependency wiring, gRPC/HTTP server start, graceful shutdown. Services self-register with `init()`.

**How it works:**

Every service has a `gserver.go` with an `init()` that registers it:

```go
// cmd/server/eureka/gserver.go
func init() {
    s := &server{}
    bootstrap.
        WithGRPC[configurations.Config](s).
        WithHTTP(s).
        WithNatsServicer(s).
        WithMonitorServicer(s).
        Register(s)
}
```

`main.go` imports all services as blank imports to trigger their `init()`:

```go
// cmd/server/main.go
import (
    _ "github.com/manabie-com/backend/cmd/server/eureka"
    _ "github.com/manabie-com/backend/cmd/server/bob"
    _ "github.com/manabie-com/backend/cmd/server/payment"
)

func main() {
    bootstrap.RunServer(context.Background())
}
```

**Required interfaces** your server struct must implement:

```go
// Every service must implement BaseServicer
type BaseServicer[T any] interface {
    ServerName() string
    InitDependencies(T, *Resources) error  // wire your repos/services
    GracefulShutdown(context.Context)
}

// Opt-in interfaces
type GRPCServicer[T any] interface {
    SetupGRPC(context.Context, *grpc.Server, T, *Resources) error
    WithUnaryServerInterceptors(T, *Resources) []grpc.UnaryServerInterceptor
    WithStreamServerInterceptors(T, *Resources) []grpc.StreamServerInterceptor
    WithServerOptions() []grpc.ServerOption
}

type HTTPServicer[T any] interface {
    SetupHTTP(configurations.Config, *gin.Engine, *bootstrap.Resources) error
}

type NatsServicer[T any] interface {
    RegisterNatsSubscribers(context.Context, T, *Resources) error
}
```

**Key file:** `internal/golibs/bootstrap/bootstrap.go`, `command.go`

---

## 3. gRPC Server Setup

**What it is:** gRPC servers with chained unary/stream interceptors for auth, logging, recovery, and timeout.

**How it works:**

```go
// cmd/server/eureka/gserver.go
func (s *server) WithUnaryServerInterceptors(c configurations.Config, rsc *bootstrap.Resources) []grpc.UnaryServerInterceptor {
    return []grpc.UnaryServerInterceptor{
        s.authInterceptor.UnaryServerInterceptor,  // JWT validation + RBAC
    }
}

func (s *server) WithStreamServerInterceptors(c configurations.Config, rsc *bootstrap.Resources) []grpc.StreamServerInterceptor {
    return []grpc.StreamServerInterceptor{
        s.authInterceptor.StreamServerInterceptor,
    }
}

func (s *server) SetupGRPC(ctx context.Context, grpcServer *grpc.Server, c configurations.Config, rsc *bootstrap.Resources) error {
    pb.RegisterEurekaServiceServer(grpcServer, s.eurekaService)
    pb.RegisterCourseServiceServer(grpcServer, s.courseService)
    // Register health check
    grpc_health_v1.RegisterHealthServer(grpcServer, health.NewServer())
    return nil
}
```

The bootstrap framework automatically adds these interceptors around yours:
- `grpc_zap` — structured request logging
- `grpc_ctxtags` — context tag injection
- Recovery interceptor (non-local envs)
- Timeout interceptor (configurable per-method via `HandlerTimeoutV2`)

**Key dependencies:**
```
google.golang.org/grpc v1.79.3
github.com/grpc-ecosystem/go-grpc-middleware v1.3.0
go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc v0.52.0
```

---

## 4. gRPC-Gateway (HTTP Bridge)

**What it is:** `grpc-gateway` exposes gRPC methods as HTTP/JSON endpoints. Services register both gRPC and HTTP handlers.

**How it works:**

```go
func (s *server) SetupHTTP(c configurations.Config, r *gin.Engine, rsc *bootstrap.Resources) error {
    mux := gateway.NewServeMux(
        gateway.WithOutgoingHeaderMatcher(clients.IsHeaderAllowed),
        gateway.WithMetadata(func(_ context.Context, request *http.Request) metadata.MD {
            return metadata.Pairs(
                "token", request.Header.Get("Authorization"),
                "pkg",   defaultIfEmpty(request.Header.Get("pkg"), "com.manabie.liz"),
                "version", defaultIfEmpty(request.Header.Get("version"), "1.0.0"),
            )
        }),
    )

    dialOpts := []grpc.DialOption{grpc.WithInsecure()}
    grpcAddr := fmt.Sprintf("localhost%s", c.Common.GRPC.Port)

    if err := pb.RegisterEurekaServiceHandlerFromEndpoint(
        context.Background(), mux, grpcAddr, dialOpts,
    ); err != nil {
        return err
    }

    // Mount at /eureka/api/v1/proxy/*
    r.Group("/eureka/api/v1").Group("/proxy/*{grpc_gateway}").Any("", gin.WrapH(mux))
    return nil
}
```

**Proto annotation** (required for HTTP mapping):
```protobuf
// proto/eureka/v1/course.proto
import "google/api/annotations.proto";

rpc GetCourse (GetCourseRequest) returns (GetCourseResponse) {
    option (google.api.http) = {
        get: "/api/v1/courses/{course_id}"
    };
}
```

**Key dependencies:**
```
github.com/grpc-ecosystem/grpc-gateway/v2
github.com/gin-gonic/gin v1.9.1
```

---

## 5. PostgreSQL / pgx

**What it is:** PostgreSQL with `pgx/v4` (legacy) and `pgx/v5` (new modules). All DB calls go through a `DBTrace` wrapper that adds OpenTelemetry spans.

**Connection setup** (via bootstrap `Resources`):

```go
// In InitDependencies:
func (s *server) InitDependencies(c configurations.Config, rsc *bootstrap.Resources) error {
    db := rsc.DB()           // returns *pgxpool.Pool (pgx/v4)
    dbv5 := rsc.DBV5()       // returns *pgxv5pool.Pool (pgx/v5)
    dbTrace := &database.DBTrace{DB: db}  // wrap for tracing
    
    // Access another service's DB:
    eurekaDB := rsc.DBWith("eureka")
    return nil
}
```

**Config struct:**
```yaml
# configs/{service}.yaml
postgres:
  databases:
    - database_name: "eureka"
      user: "postgres"
      password: "example"
      host: "localhost"
      port: 5432
      max_conns: 20
      use_cloud_sql_connector: false  # set true for GCP Cloud SQL
```

**DBTrace wrapper** adds a span to every query:
```go
// internal/golibs/database/trace.go
type DBTrace struct {
    DB database.Ext
}

func (d *DBTrace) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
    ctx, span := interceptors.StartSpan(ctx, "DBTrace.QueryRow")
    defer span.End()
    return d.DB.QueryRow(ctx, sql, args...)
}
```

**Repository pattern** — interface in domain, implementation in `postgres/`:
```go
// repository/storage.go — backend-agnostic interface
type SchoolHistoryRepo interface {
    FindByStudentIDs(ctx context.Context, db database.Ext, studentIDs []string) ([]domain.SchoolHistory, error)
}

// repository/postgres/school_history.go — concrete implementation
type SchoolHistoryRepo struct{}

func (r *SchoolHistoryRepo) FindByStudentIDs(ctx context.Context, db database.Ext, studentIDs []string) ([]domain.SchoolHistory, error) {
    ctx, span := interceptors.StartSpan(ctx, "SchoolHistoryRepo.FindByStudentIDs")
    defer span.End()

    stmt := fmt.Sprintf(`SELECT %s FROM school_history WHERE deleted_at IS NULL AND student_id = ANY($1::TEXT[])`, ...)
    if err := database.Select(ctx, db, stmt, database.TextArray(studentIDs)).ScanAll(results); err != nil {
        return nil, err
    }
    return results.ToEntities(), nil
}
```

**pgtype helpers** used from `internal/golibs/database/`:
- `database.Text(s)` → `pgtype.Text`
- `database.TextArray(ss)` → `pgtype.TextArray`
- `database.Timestamptz(t)` → `pgtype.Timestamptz`

**Key dependencies:**
```
github.com/jackc/pgx/v4 v4.18.3
github.com/jackc/pgx/v5 v5.9.2
cloud.google.com/go/cloudsqlconn v1.6.0   # GCP Cloud SQL connector
```

---

## 6. sqlc — Type-safe SQL

**What it is:** [sqlc](https://sqlc.dev) generates type-safe Go from SQL queries. Used in Eureka v2 modules.

**Config** (`internal/eureka/v2/sqlc.yaml`):
```yaml
version: "2"
plugins:
  - name: golang
    wasm:
      url: https://github.com/manabie-com/sqlc-gen-go/releases/download/v1.0.0-manabie/sqlc-gen-go.wasm
      sha256: 9b33820707e741e68ef49000189455ee4a3985a96a29e3e665d766709fdf5007

sql:
  - engine: "postgresql"
    queries: "modules/learning_time/repository/postgres/queries/"
    schema: "../eureka.sql"
    codegen:
      - out: modules/learning_time/repository/postgres/db
        plugin: golang
        options:
          emit_tracing:
            import: "github.com/manabie-com/backend/internal/golibs/interceptors"
            code:
              - "ctx, span := interceptors.StartSpan(ctx, \"Queries.{{.MethodName}}\")"
              - "defer span.End()"
          go_generate_mock: "go run github.com/vektra/mockery/v2 --name=Querier --srcpkg=. --output=..."
          package: "db"
          sql_package: "pgx/v4"
          emit_interface: true
          emit_err_nil_if_no_rows: true
```

**Query file** (`modules/{module}/repository/postgres/queries/table.sql`):
```sql
-- name: GetAssignmentDetail :one
SELECT a.id, a.subject_id, COALESCE(s.name, '') AS subject_name
FROM ai_tutor_assignments a
LEFT JOIN subject s ON s.subject_id = a.subject_id AND s.deleted_at IS NULL
WHERE a.id = @assignment_id AND a.deleted_at IS NULL;

-- Dynamic optional filters use: -- :if @param_name
-- name: SearchAssignments :many
SELECT a.id, COALESCE(r.content, '') AS rubric_content
FROM ai_tutor_assignments a
LEFT JOIN ai_tutor_assignment_rubrics r ON r.assignment_id = a.id
WHERE TRUE
  AND a.subject_id = @subject_id   -- :if @subject_id
  AND a.name ILIKE @search_criteria -- :if @search_criteria
  AND a.deleted_at IS NULL
ORDER BY a.updated_at DESC
LIMIT @result_limit;
```

**Directory layout:**
```
modules/{module}/repository/postgres/
├── queries/          ← hand-written .sql files
├── db/               ← generated Go code (do not edit)
│   ├── querier.go    ← interface
│   ├── db.go         ← New() constructor
│   └── table.sql.go  ← method implementations
└── repo.go           ← your repo struct using db.Querier
```

**Regenerate:**
```bash
make eureka-gen-sqlc-v2
```

---

## 7. NATS JetStream

**What it is:** [NATS JetStream](https://docs.nats.io/nats-concepts/jetstream) for persistent pub/sub messaging between services.

**Config:**
```yaml
nats_jetstream:
  address: "nats:4222"
  user: "default"
  password: "password"
  max_redelivery: 3
  default_ack_wait: 30s
  is_local: true
```

**Subscriber registration** (called by bootstrap):
```go
func (s *server) RegisterNatsSubscribers(ctx context.Context, c configurations.Config, rsc *bootstrap.Resources) error {
    js := rsc.NatsJS()  // nats.JetStreamManagement

    handler := func(ctx context.Context, msg *nats.Msg) error {
        var event MyEvent
        if err := proto.Unmarshal(msg.Data, &event); err != nil {
            return err
        }
        return s.myUsecase.HandleEvent(ctx, &event)
    }

    _, err := js.Subscribe(ctx, "eureka.learning-time.created", handler, &nats.ConsumerConfig{
        Durable: "eureka-learning-time-processor",
        AckPolicy: nats.AckExplicit,
    })
    return err
}
```

**Publisher:**
```go
// Inject nats.JetStreamManagement into usecase or service
func (svc *MyService) PublishEvent(ctx context.Context, event *pb.Event) error {
    data, _ := proto.Marshal(event)
    _, err := svc.js.Publish(ctx, "eureka.learning-time.created", data)
    return err
}
```

**Subject naming:** `{service}.{module}.{event}` — e.g., `eureka.learning-time.created`

**Key dependency:**
```
github.com/nats-io/nats.go v1.39.1
```

---

## 8. Kafka

**What it is:** Apache Kafka for high-throughput event streaming (used alongside NATS for specific data flows).

**Config:**
```yaml
kafka:
  address:
    - "kafka:9092"
  is_local: true
  object_name_prefix: "manabie-"
```

**Consumer registration** (called by bootstrap):
```go
type KafkaServicer[T any] interface {
    InitKafkaConsumers(context.Context, T, *Resources) error
}

func (s *server) InitKafkaConsumers(ctx context.Context, c configurations.Config, rsc *bootstrap.Resources) error {
    kafkaMgmt := rsc.KafkaMgmt()

    return kafkaMgmt.RegisterConsumerGroup(
        ctx,
        "manabie-ai-tutor-events",      // topic
        "eureka-ai-tutor-processor",    // consumer group
        func(ctx context.Context, key string, value []byte) error {
            return s.aiTutorUsecase.ProcessEvent(ctx, key, value)
        },
    )
}
```

**Key dependency:**
```
github.com/Shopify/sarama v1.37.2
```

---

## 9. Authentication & RBAC

**What it is:** JWT validation (Firebase or Keycloak) + role-based access control declared per-endpoint.

**Part 1 — Token issuers** (`configurations/config.yaml`):
```yaml
authentication:
  issuers:
    - issuer: "https://securetoken.google.com/your-project"
      jwks_endpoint: "https://www.googleapis.com/robot/v1/metadata/x509/securetoken@system.gserviceaccount.com"
    - issuer: "https://keycloak:8080/auth/realms/manabie"
      jwks_endpoint: "https://keycloak:8080/auth/realms/manabie/protocol/openid-connect/certs"
```

**Part 2 — RBAC declaration** (`cmd/server/{service}/auth.go`):
```go
// Endpoints that bypass JWT validation completely
var ignoreAuthEndpoint = []string{
    "/grpc.health.v1.Health/Check",
    "/auth.v1.AuthService/ExchangeToken",
}

// Endpoints and their allowed roles (nil = any authenticated user)
var rbacDecider = map[string][]string{
    "/eureka.v1.CourseService/CreateCourse": {
        constant.RoleSchoolAdmin,
        constant.RoleHQStaff,
        constant.RoleContentManager,
    },
    "/eureka.v1.CourseService/GetCourse": nil,  // any authenticated user
}

func authInterceptor(c *configurations.Config, l *zap.Logger, db database.QueryExecer) *interceptors.Auth {
    groupDecider := &interceptors.GroupDecider{
        GroupFetcher: func(ctx context.Context, userID string) ([]string, error) {
            userRepo := &repository.LegacyUserRepo{}
            return interceptors.RetrieveUserRoles(ctx, userRepo, db)
        },
        AllowedGroups: rbacDecider,
    }

    auth, err := interceptors.NewAuth(ignoreAuthEndpoint, groupDecider, c.Authentication.Issuers)
    if err != nil {
        panic(err)
    }
    return auth
}
```

**Part 3 — Multi-tenancy (resource_path):**

Every request carries a `resource_path` (tenant identifier) extracted from the JWT claims and stored in context. Always use it:

```go
// Read from context — never from request payload
resourcePath, err := interceptors.ResourcePathFromContext(ctx)

// Always include in INSERT
entity.ResourcePath = database.Text(resourcePath)

// Always filter in SELECT (for tenant-scoped tables)
query := `SELECT * FROM courses WHERE course_id = $1 AND resource_path = $2`
```

**Part 4 — Reading user identity from context:**
```go
userID, err := interceptors.UserIDFromContext(ctx)
claims, err := interceptors.JWTClaimsFromContext(ctx)
```

**Key dependencies:**
```
firebase.google.com/go/v4 v4.13.0
github.com/Nerzal/gocloak/v13 v13.9.0     # Keycloak
github.com/square/go-jose/v3               # JWT
```

---

## 10. Config Loading (Three-Tier)

**What it is:** YAML config merged from three layers: common (shared) → service-specific → encrypted secrets (SOPS). Each layer overrides the previous.

**How to load:**
```go
// In cmd/server/{service}/set_up.go or via bootstrap command flags
cfg, err := configs.LoadAll[configurations.Config](
    commonConfigPath, // e.g., "configs/common.yaml"
    configPath,       // e.g., "configs/eureka.yaml"
    secretsPath,      // e.g., "secrets/eureka.yaml" (SOPS-encrypted)
)
```

Bootstrap automatically wires the three flags as cobra `PersistentFlags`:
- `--commonConfigPath`
- `--configPath`
- `--secretsPath`

**Config struct pattern:**
```go
// internal/{service}/configurations/config.go
type Config struct {
    Common         configs.CommonConfig      `yaml:"common"`
    Postgres       configs.PostgresConfigV2  `yaml:"postgres"`
    NatsJetstream  configs.NatsJetStreamConfig `yaml:"nats_jetstream"`
    GRPCClients    configs.GRPCClientsConfig  `yaml:"grpc_clients"`
    Authentication AuthenticationConfig      `yaml:"authentication"`

    // Service-specific
    Elasticsearch  ElasticSearchConfig       `yaml:"elasticsearch"`
    GCS            GCSConfig                 `yaml:"gcs"`
}
```

**Encrypted secrets** use [SOPS](https://github.com/getsops/sops) with GCP KMS:
```yaml
# secrets/eureka.yaml (encrypted — never commit plaintext)
postgres:
  databases:
    - password: ENC[AES256_GCM,data=...,tag=...,type=str]
```

**Key dependency:**
```
github.com/getsops/sops/v3 v3.9.0
gopkg.in/yaml.v3
```

---

## 11. Error Handling

**What it is:** Three-layer error strategy: sentinel errors at domain layer, PostgreSQL error mapping, and gRPC status codes at the transport boundary.

**Layer 1 — Sentinel errors** (module-scoped):
```go
// internal/{service}/errors.go or within each module
var (
    ErrDeactivatedUser      = fmt.Errorf("deactivated user")
    ErrOrganizationNotFound = fmt.Errorf("organization_not_found")
    ErrInvalidSignature     = fmt.Errorf("invalid signature")
)
```

**Layer 2 — Error wrapping** (always wrap with context):
```go
// Wrap at every layer boundary
if err := repo.GetByID(ctx, db, id); err != nil {
    return fmt.Errorf("CourseUsecase.GetCourse: %w", err)
}
```

**Layer 3 — gRPC status mapping** at transport boundary:
```go
// internal/golibs/errorx/errorx.go
func ToStatusError(err error) error {
    if pgErr, ok := errors.Cause(err).(*pgconn.PgError); ok {
        switch pgErr.Code {
        case pgerrcode.UniqueViolation:
            return status.Error(codes.AlreadyExists, pgErr.Message)
        case pgerrcode.ForeignKeyViolation:
            return status.Error(codes.InvalidArgument, pgErr.Message)
        }
    }
    return status.Convert(err).Err()
}

// In gRPC handler:
func (s *CourseService) CreateCourse(ctx context.Context, req *pb.CreateCourseRequest) (*pb.CreateCourseResponse, error) {
    result, err := s.usecase.Create(ctx, req)
    if err != nil {
        return nil, errorx.ToStatusError(err)  // converts to gRPC status
    }
    return result, nil
}
```

**gRPC status code conventions:**

| Situation | Code |
|---|---|
| Invalid/missing JWT | `codes.PermissionDenied` |
| Role not in allowed list | `codes.PermissionDenied` |
| Missing required field | `codes.InvalidArgument` |
| Resource not found | `codes.NotFound` |
| Duplicate (unique constraint) | `codes.AlreadyExists` |
| Unexpected DB error | `codes.Internal` |

**v2 module errors** use a typed error system:
```go
// internal/eureka/v2/pkg/errors/
errors.NewValidationError("name cannot be empty", nil)
errors.NewDBError("AcademicYearRepo.GetByID", err)
errors.NewGrpcError(err, transport.GrpcErrorMap)  // maps domain errors → gRPC codes
```

---

## 12. Mock Generation

**What it is:** Two complementary mock generation strategies: a custom reflection-based tool for repository structs, and `mockery/v2` for interfaces (especially sqlc-generated `Querier`).

**Strategy A — Custom tool** (for repository structs):
```bash
go run cmd/utils/main.go mock eureka
# Output: mock/eureka/
```

**Strategy B — mockery/v2** (wired into sqlc codegen):
```yaml
# In sqlc.yaml options:
go_generate_mock: >
  go run github.com/vektra/mockery/v2
  --name=Querier
  --srcpkg=.
  --output=$PROJECT_ROOT/mock/eureka/v2/modules/learning_time/repository/postgres/db
  --outpkg=mock_db
  --filename=querier.go
```

Run all mock generation:
```bash
make gen-mock-repo         # all services
make service=eureka gen-mock-service  # one service
make eureka-gen-sqlc-v2   # regenerates sqlc + mocks together
```

**Using mocks in tests:**
```go
import mock_db "github.com/manabie-com/backend/mock/eureka/v2/modules/learning_time/repository/postgres/db"

func TestMyUsecase(t *testing.T) {
    mockQuerier := &mock_db.MockQuerier{}
    mockQuerier.On("GetLearningTime", mock.Anything, mock.Anything).
        Return(&db.LearningTime{ID: "123"}, nil)

    repo := &postgres.LearningTimeRepo{querier: mockQuerier}
    result, err := repo.GetByID(context.Background(), nil, "123")
    assert.NoError(t, err)
    mockQuerier.AssertExpectations(t)
}
```

**Key dependency:**
```
github.com/vektra/mockery/v2 v2.46.0
github.com/stretchr/testify (mock assertions)
```

---

## 13. BDD Testing (Godog)

**What it is:** Cucumber-style integration tests using [Godog](https://github.com/cucumber/godog). All state flows through `context.Context` for concurrent test safety.

**Feature file** (`features/{service}/*.feature`):
```gherkin
Feature: User Submit Lesson Reports

  Background:
    When enter a school
    Given have some teacher accounts
    And have some student accounts
    And have some courses

  Scenario: Admin cannot submit report when missing permission
    Given user signed in as school admin
    And user creates a new lesson with "individual" teaching method and all required fields
    And returns "OK" status code
    When user submits the created individual lesson report
    Then returns "Internal" status code

  Scenario Outline: Retrieve lessons by calendar view
    Given user signed in as school admin
    When user retrieves lessons on "<calendar_view>" from "<from_date>" to "<to_date>"
    Then returns "OK" status code

    Examples:
      | calendar_view | from_date  | to_date    |
      | DAILY         | 2022-09-06 | 2022-09-06 |
      | WEEKLY        | 2022-09-12 | 2022-09-18 |
```

**Step definition pattern** (every step takes and returns `context.Context`):
```go
// features/{service}/steps.go
func (s *suite) stepUserSignedInAs(ctx context.Context, role string) (context.Context, error) {
    authInfo, err := generateAuthForRole(ctx, role)
    if err != nil {
        return ctx, err
    }
    // Store in context for subsequent steps
    ctx = contextWithAuthInfo(ctx, authInfo)
    return ctx, nil
}

func (s *suite) stepCreateLesson(ctx context.Context, teachingMethod string) (context.Context, error) {
    authInfo := authInfoFromContext(ctx)
    resp, err := s.lessonClient.CreateLesson(contextWithAuth(ctx, authInfo), &req)
    ctx = contextWithLastResponse(ctx, resp, err)
    return ctx, nil
}
```

**BDD init** (`features/{service}/bdd_init.go`):
```go
func InitScenario(ctx *godog.ScenarioContext, s *suite) {
    ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
        return ctx, nil
    })
    ctx.Step(`^user signed in as (.+)$`, s.stepUserSignedInAs)
    ctx.Step(`^user creates a new lesson with "([^"]*)" teaching method`, s.stepCreateLesson)
    ctx.Step(`^returns "([^"]*)" status code$`, s.stepReturnsStatusCode)
}
```

**Run:**
```bash
./local/run.bash bdd -s eureka           # run eureka BDD tests
./local/run.bash bdd -p features/eureka/ # run by path
```

**Key dependency:**
```
github.com/cucumber/godog v0.12.6
```

---

## 14. Unit Testing

**What it is:** Standard Go table-driven tests with testify and mocks. Tests are parallel and isolated with a `newSuite` factory function.

**Pattern:**
```go
func TestCourseUsecase_GetCourse(t *testing.T) {
    t.Parallel()

    type suite struct {
        usecase   *CourseUsecase
        mockRepo  *mock_repository.MockCourseRepo
        mockDB    *mock_db.MockQuerier
    }

    newSuite := func() *suite {
        mockRepo := &mock_repository.MockCourseRepo{}
        mockDB := &mock_db.MockQuerier{}
        return &suite{
            usecase:  NewCourseUsecase(mockRepo, &database.DBTrace{DB: nil}),
            mockRepo: mockRepo,
            mockDB:   mockDB,
        }
    }

    t.Run("returns error when course not found", func(t *testing.T) {
        t.Parallel()
        s := newSuite()

        s.mockRepo.On("GetByID", mock.Anything, mock.Anything, "course-1").
            Once().Return(nil, pgx.ErrNoRows)

        _, err := s.usecase.GetCourse(context.Background(), "course-1")

        assert.ErrorIs(t, err, pgx.ErrNoRows)
        s.mockRepo.AssertExpectations(t)
    })

    t.Run("returns course when found", func(t *testing.T) {
        t.Parallel()
        s := newSuite()
        expected := &domain.Course{ID: "course-1", Name: "Math"}

        s.mockRepo.On("GetByID", mock.Anything, mock.Anything, "course-1").
            Once().Return(expected, nil)

        result, err := s.usecase.GetCourse(context.Background(), "course-1")

        assert.NoError(t, err)
        assert.Equal(t, expected, result)
    })
}
```

**Run:**
```bash
make test-unit                            # all, 3 iterations + coverage
make service=eureka unit-test-service     # single service
go test ./internal/eureka/... -run ^TestCourseUsecase_GetCourse$  # single test
```

---

## 15. Database Migrations

**What it is:** [golang-migrate](https://github.com/golang-migrate/migrate) SQL files, one pair per version, applied sequentially.

**File naming:**
```
migrations/{service}/{version}_migrate.up.sql
migrations/{service}/{version}_migrate.down.sql
```

**Example:**
```sql
-- migrations/eureka/1060_migrate.up.sql
CREATE TABLE learning_time (
    id              TEXT        NOT NULL,
    session_id      TEXT        NOT NULL,
    student_id      TEXT        NOT NULL,
    duration_sec    INTEGER     NOT NULL DEFAULT 0,
    resource_path   TEXT        NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ,
    CONSTRAINT learning_time_pk PRIMARY KEY (id)
);

CREATE INDEX learning_time_session_idx ON learning_time (session_id) WHERE deleted_at IS NULL;
```

```sql
-- migrations/eureka/1060_migrate.down.sql
DROP TABLE IF EXISTS learning_time;
```

**Run migrations:**
```bash
# Via local stack (recommended)
./local/run.bash start -m migration -s eureka

# Direct golang-migrate
migrate -path migrations/eureka -database "postgres://..." up
```

Migrations are also applied automatically at service startup when `migration_mode: auto` is set.

---

## 16. Observability (OpenTelemetry)

**What it is:** Distributed tracing and metrics via OpenTelemetry. Every gRPC call, DB query, and NATS message is automatically traced.

**Span creation** (used in every repository and usecase method):
```go
import "github.com/manabie-com/backend/internal/golibs/interceptors"

func (r *CourseRepo) GetByID(ctx context.Context, db database.Ext, id string) (*domain.Course, error) {
    ctx, span := interceptors.StartSpan(ctx, "CourseRepo.GetByID")
    defer span.End()

    // All DB calls within this span are child spans (via DBTrace)
    ...
}
```

Spans are automatically created for:
- Every gRPC unary call via `otelgrpc` interceptor
- Every DB query via `DBTrace` wrapper
- Every sqlc method via `emit_tracing` in `sqlc.yaml`

**Exporters configured in bootstrap:**
```yaml
# configs/common.yaml
telemetry:
  trace_exporter: "jaeger"        # or "otlp" for production
  jaeger_endpoint: "http://jaeger:14268/api/traces"
  otlp_endpoint: "otel-collector:4317"
  metrics_port: ":9090"           # Prometheus scrape endpoint
```

**Metrics** (Prometheus + OpenCensus bridge):
```go
// gRPC server metrics registered automatically:
// - grpc.io/server/server_latency (histogram by method)
// - grpc.io/server/received_bytes_per_rpc
// - grpc.io/server/sent_bytes_per_rpc
```

**Key dependencies:**
```
go.opentelemetry.io/otel v1.43.0
go.opentelemetry.io/otel/exporters/jaeger v1.17.0
go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.21.0
go.opentelemetry.io/otel/sdk/metric v1.43.0
contrib.go.opencensus.io/exporter/prometheus v0.4.2
```

---

## 17. Redis

**What it is:** Redis for caching. Deployed as a sidecar via Helm. Services opt-in via config.

**Client setup:**
```go
// internal/golibs/bootstrap/resource.go
func (rsc *Resources) Redis() *redis.Client {
    return rsc.redis
}
```

**Config:**
```yaml
redis:
  address: "redis:6379"
  password: ""
  db: 0
```

**Usage pattern:**
```go
func (svc *MyService) GetCachedCourse(ctx context.Context, id string) (*domain.Course, error) {
    key := fmt.Sprintf("course:%s", id)

    cached, err := svc.redis.Get(ctx, key).Result()
    if err == nil {
        var course domain.Course
        json.Unmarshal([]byte(cached), &course)
        return &course, nil
    }

    course, err := svc.repo.GetByID(ctx, svc.db, id)
    if err != nil {
        return nil, err
    }

    data, _ := json.Marshal(course)
    svc.redis.Set(ctx, key, data, 5*time.Minute)
    return course, nil
}
```

**Key dependencies:**
```
github.com/redis/go-redis/v9 v9.1.0
github.com/go-redis/redismock/v9 v9.0.3   # for testing
```

---

## 18. Linting

**What it is:** `golangci-lint v2` with import ordering enforced by `gci`.

**Config** (`.golangci.yaml`):
```yaml
version: "2"

linters:
  default: none
  enable:
    - bodyclose      # check HTTP response bodies are closed
    - copyloopvar    # catch loop variable capture bugs
    - errcheck       # all errors must be checked
    - gocritic       # style and correctness checks
    - gocyclo        # cyclomatic complexity
    - gosec          # security checks
    - govet          # go vet checks
    - ineffassign    # detect ineffectual assignments
    - staticcheck    # comprehensive static analysis
    - unused         # detect unused code

formatters:
  enable:
    - gci            # import ordering
    - gofmt
    - goimports
  settings:
    gci:
      sections:
        - standard                         # 1. stdlib
        - prefix(github.com/manabie-com)   # 2. internal packages
        - default                           # 3. third-party
      custom-order: true

issues:
  exclusions:
    rules:
      - linters: [unused, goconst]
        path: features             # Godog step defs cause false positives
    paths:
      - ^mock/                     # generated code
      - ^pkg/                      # generated protobuf

run:
  timeout: 20m
  tests: false
```

**Import ordering example:**
```go
import (
    "context"       // 1. stdlib
    "fmt"

    "github.com/manabie-com/backend/internal/golibs/database"  // 2. manabie
    "github.com/manabie-com/backend/internal/eureka/v2/domain"

    "github.com/jackc/pgx/v4"    // 3. third-party
    "google.golang.org/grpc"
)
```

**Run:**
```bash
make lint
```

---

## 19. Protobuf / buf

**What it is:** Protocol Buffers for service contracts, managed by [buf](https://buf.build). Generates Go server/client stubs and TypeScript clients.

**Directory structure:**
```
proto/
├── buf.yaml                # linting + breaking change rules
├── eureka/
│   └── v1/
│       ├── course.proto
│       └── assessment.proto
└── options/
    └── annotations.proto   # custom annotations
```

**`proto/buf.yaml`:**
```yaml
version: v1beta1
build:
  roots:
    - .
lint:
  use:
    - MINIMAL
  ignore:
    - options/annotations.proto
breaking:
  use:
    - WIRE_JSON       # detect breaking changes in wire/JSON format
deps:
  - buf.build/envoyproxy/protoc-gen-validate
```

**Proto file conventions:**
```protobuf
syntax = "proto3";
package eureka.v1;

import "google/api/annotations.proto";
import "validate/validate.proto";

option go_package = "github.com/manabie-com/backend/pkg/manabuf/eureka/v1;epb";

service CourseService {
    rpc CreateCourse(CreateCourseRequest) returns (CreateCourseResponse) {
        option (google.api.http) = {
            post: "/api/v1/courses"
            body: "*"
        };
    }
}

message CreateCourseRequest {
    string name = 1 [(validate.rules).string.min_len = 1];
    string school_id = 2;
}
```

**Generate Go code:**
```bash
make gen-proto-go
# Output: pkg/manabuf/{service}/v1/*.pb.go + *_grpc.pb.go + *.pb.gw.go
```

**TypeScript generation** (`buf.gen.yaml` — for web clients):
```yaml
version: v1
plugins:
  - plugin: es
    out: .
    opt: [target=ts, import_extension=none]
  - plugin: connect-query-react
    out: .
    opt: [target=ts, import-hook-from=@tanstack/react-query]
```

---

## 20. Local Docker Compose Stack

**What it is:** Full local development environment via Docker Compose, managed by `local/run.bash`.

**Core workflow:**
```bash
# First-time setup
./local/run.bash

# Normal dev loop — build Go binary and hot-swap into running container
./local/run.bash start -s eureka

# Skip Docker image rebuild (faster iteration)
./local/run.bash start -b false -s eureka

# Run migrations then start
./local/run.bash start -m migration -s eureka

# Remote debugger (Delve on port 40000)
./local/run.bash start -m debug -s eureka

# Stop all services (removes kafka/postgres volumes)
./local/run.bash stop

# Run BDD tests inside gandalf container
./local/run.bash bdd -s eureka
./local/run.bash bdd -p features/eureka/

# Run a cron job
./local/run.bash cron -n eureka-cronjob-auto-ai-marking
```

**Build script** (`local/build-code-golang.bash`) cross-compiles to `linux/amd64`:
- `build/server` — main server binary
- `build/bdd.test` — BDD test runner
- `build/stub` — stub service

**Service-level Docker Compose** (integration test DB example):
```yaml
# internal/eureka/tests/docker-compose.yaml
services:
  postgres-eureka:
    image: postgres:14-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: example
      POSTGRES_DB: eureka
    ports:
      - "15433:5432"
    volumes:
      - ../../../migrations/eureka:/docker-entrypoint-initdb.d
```

---

## 21. Kubernetes / Helm

**What it is:** Services deployed to Kubernetes via Helm charts. Local development uses [Kind](https://kind.sigs.k8s.io/) + Skaffold.

**Helm chart structure:**
```
deployments/helm/backend/
├── Chart.yaml
├── values.yaml              # base values
├── values-stag.yaml         # staging overrides
├── values-prod.yaml         # production overrides
└── templates/
    ├── deployment.yaml
    ├── service.yaml
    ├── configmap.yaml
    └── hpa.yaml
```

**`values.yaml` (excerpt):**
```yaml
global:
  image:
    repository: asia.gcr.io/your-project/backend
    tag: "latest"
  cloudSQLCommonInstance: "project:region:instance"

services:
  eureka:
    replicaCount: 2
    resources:
      requests:
        cpu: "100m"
        memory: "256Mi"
      limits:
        cpu: "500m"
        memory: "512Mi"
    livenessProbe:
      grpc:
        service: eureka
        port: 5120
    readinessProbe:
      grpc:
        service: eureka
        port: 5120

caching:
  redis:
    enabled: true
    image:
      repository: redis
      tag: 7.2.0-alpine3.18
```

**Skaffold local deployment:**
```bash
# Full cluster (Kind)
./deployments/sk.bash

# Specific services only
./deployments/sk.bash -s eureka,bob

# Quick binary hot-swap (no full redeploy)
./deployments/sk.bash -b eureka,bob
```

---

## 22. Key Dependencies (go.mod)

```
module github.com/manabie-com/backend
go 1.25.8

# gRPC
google.golang.org/grpc                    v1.79.3
google.golang.org/protobuf                v1.36.10
github.com/grpc-ecosystem/grpc-gateway/v2
github.com/grpc-ecosystem/go-grpc-middleware v1.3.0

# HTTP
github.com/gin-gonic/gin                  v1.9.1
github.com/gin-contrib/zap                v0.0.1

# Database
github.com/jackc/pgx/v4                   v4.18.3
github.com/jackc/pgx/v5                   v5.9.2
cloud.google.com/go/cloudsqlconn          v1.6.0
cloud.google.com/go/alloydbconn          v1.4.0
github.com/golang-migrate/migrate/v4      v4.18.3

# Messaging
github.com/nats-io/nats.go               v1.39.1
github.com/Shopify/sarama                v1.37.2    # Kafka

# Auth
firebase.google.com/go/v4               v4.13.0
github.com/Nerzal/gocloak/v13           v13.9.0    # Keycloak

# Observability
go.opentelemetry.io/otel                  v1.43.0
go.opentelemetry.io/otel/exporters/jaeger v1.17.0
go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.21.0
go.opentelemetry.io/otel/sdk/metric       v1.43.0
contrib.go.opencensus.io/exporter/prometheus v0.4.2

# Cache
github.com/redis/go-redis/v9             v9.1.0

# Config
github.com/getsops/sops/v3               v3.9.0
gopkg.in/yaml.v3
github.com/spf13/cobra

# Logging
go.uber.org/zap                           v1.27.0

# Testing
github.com/cucumber/godog                 v0.12.6
github.com/stretchr/testify
github.com/vektra/mockery/v2              v2.46.0
github.com/bxcodec/faker/v3               v3.8.0    # test data generation

# Linting
# golangci-lint v2 (installed separately, not in go.mod)
```

---

## Quick-Start Checklist for a New Project

To replicate this architecture from scratch:

- [ ] Create monorepo with `cmd/server/main.go` importing service packages
- [ ] Copy `internal/golibs/bootstrap/` for the service lifecycle framework
- [ ] Implement `BaseServicer[T]` + opt-in interfaces in each service's `gserver.go`
- [ ] Set up three-tier config loading with `configs.LoadAll[T]`
- [ ] Add `auth.go` with `ignoreAuthEndpoint` and `rbacDecider` for each service
- [ ] Create JWT validators for Firebase and/or Keycloak issuers
- [ ] Set up pgxpool with `DBTrace` wrapper
- [ ] Create migration files under `migrations/{service}/`
- [ ] Configure `sqlc.yaml` with WASM plugin for new modules
- [ ] Write `.sql` query files with dynamic filter pattern (`-- :if @param`)
- [ ] Wire `errorx.ToStatusError` at every gRPC handler boundary
- [ ] Configure `otelgrpc` interceptor + Jaeger/OTLP exporter in bootstrap
- [ ] Set up `.golangci.yaml` with `gci` import ordering
- [ ] Configure `proto/buf.yaml` with MINIMAL lint + WIRE_JSON breaking rules
- [ ] Write `.feature` files with Godog context-based step definitions
- [ ] Set up `local/run.bash` + Docker Compose for local development
