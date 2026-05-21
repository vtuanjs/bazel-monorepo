---
name: integration-test
description: Write an integration test for a usecase method, appending to temp_test.go. Triggers on "integration test", "add to temp_test", "test against real DB".
argument-hint: "<usecase method to test>"
---

Write an integration test for **$ARGUMENTS** — calls usecase directly against real DB, no gRPC/HTTP layer. Lives in `temp_test.go` (gitignored) in the usecase package.

## Steps

### 1. Read the usecase
Find the usecase struct name, which fields the method touches, and the interfaces each field satisfies (check `repository/storage.go`).

### 2. Find or create temp_test.go

```bash
grep -rl "database.NewPool\|PostgresDatabaseConfig" ./internal/eureka/v2/modules/<module>/usecase/
```

- **Found**: reuse its DB config, JWT claim setup, and no-op types already defined
- **Not found**: create `temp_test.go` with the structure below; ask user for DB credentials (user, port, host, DBName, resource_path, userID)

### 3. Map fields to concrete implementations

```bash
grep -rn "func.*<MethodName>" internal/eureka/v2/modules/ --include="*.go" | grep -v "_test.go\|mock"
```

- `module/repository/postgres/<repo>.go` — always use constructor (`postgres.NewSubmissionRepo()`), never bare struct literal (leaves internal `querier` nil → panic)
- `module/repository/postgres/db/` — sqlc querier; init with `db.New()` aliased as `module_db`
- Cross-module: another module's `repository/postgres/` (e.g. `book_postgres.NewLearningSubmissionRepo()`)
- External services (Kafka, HTTP): no-op struct returning `nil`

### 4. Write the test

```go
// no-op for external services only
type NoopSubmissionPublisher struct{}

func (n *NoopSubmissionPublisher) PublishSubmissionRemoval(_ context.Context, _ domain.SubmissionRemoval) error {
	return nil
}

func TestAssessmentUsecaseImpl_ResetStudentStudyPlan(t *testing.T) {
	cfg := configs.PostgresDatabaseConfig{
		MaxConns: 1,
		User:     "<db-user>",
		Password: "",
		Host:     "127.0.0.1",
		Port:     "<proxy-port>",
		DBName:   "eureka",
	}

	zapLogger := logger.NewZapLogger(zap.DebugLevel.String(), true)
	pool, _, _ := database.NewPool(context.Background(), zapLogger, cfg)
	eurekaDB := &database.DBTrace{DB: pool}

	ctx := context.Background()
	claim := interceptors.CustomClaims{
		Manabie: &interceptors.ManabieClaims{
			ResourcePath: "<resource-path>",
			DefaultRole:  constants.RoleMarkingStaff,
			UserGroup:    entities.UserGroupSchoolAdmin,
			UserID:       "<user-id>",
		},
	}
	ctx = interceptors.ContextWithJWTClaims(ctx, &claim)
	ctx = interceptors.ContextWithUserRoles(ctx, []string{constants.RoleMarkingStaff})
	ctx = interceptors.ContextWithUserID(ctx, "<user-id>")

	sut := &AssessmentUsecaseImpl{
		DB:                            eurekaDB,
		AssessmentQuerier:             assessment_db.New(),
		SubmissionRemoverRepo:         postgres.NewSubmissionRepo(),
		SessionRemoverRepo:            postgres.NewAssessmentSessionRepo(),
		FeedbackSessionRemoverRepo:    postgres.NewFeedbackSessionRepo(),
		LearningTimeWriterRepo:        learning_time_postgres.NewLearningTimePostgresRepo(),
		LearningSubmissionRemoverRepo: book_postgres.NewLearningSubmissionRepo(),
		SubmissionRemovalPublisher:    &NoopSubmissionPublisher{},
	}

	t.Run("ResetStudentStudyPlan", func(t *testing.T) {
		err := sut.ResetStudentStudyPlan(ctx, "TODO: course-id", []string{"TODO: student-id"})
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println("ResetStudentStudyPlan OK")
	})
}
```

- Wire only fields the method actually uses; leave others zero/nil
- External services (Kafka, Unleash) → no-op structs returning `nil`
- Leave domain IDs as `"TODO: ..."` — user fills in before running
- Define no-op types above the test function; skip if already defined in file

### 5. Verify and run

```bash
# Verify compilation
go build ./internal/eureka/v2/modules/<module>/usecase/...

# Run test (requires cloud SQL proxy running locally)
go test ./internal/eureka/v2/modules/<module>/usecase/... -run ^Test<Struct>_<Method>$ -v
```

## Import ordering (gci enforced)

`stdlib → github.com/manabie-com (alphabetical) → third-party`

Use module-scoped aliases to avoid collision with `db database.Ext`: `assessment_db`, `book_postgres`, `learning_time_postgres`
