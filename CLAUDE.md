# CLAUDE.md

Rules for writing code in this repo with Claude Code. Read this file first, then open the reference files in
[Copy these examples](#copy-these-examples) before writing anything.

This is a **Go + Gin + GORM + PostgreSQL** service boilerplate. The `users` module is the worked example.
It follows the same API conventions as the Fastify boilerplate (error format, validation messages, trace headers).

## How to work

1. **Read before you write.** Open the reference files for the kind of code you are adding.
2. **Plan first for anything bigger than one function.** List the files you will add or change, then wait for "go".
3. **Smallest change that does the job.** Only add what was asked. No extra endpoints, options or abstractions.
4. **Stay inside the module** you were asked to change. Register new routes in `app/server.go`, nothing else outside the module.
5. **Finish with the checks.** `make fmt`, `make check` (format, vet, unit tests), and `make migrate-test` then
   `make e2e` when an endpoint, validation, migration or error changed. Fix what they report.

## Commands

```bash
make air              # dev server with hot reload (needs air and a .env, see .env.example)
make run              # go run main.go
make test             # unit tests with coverage (everything except tests/e2e)
make check            # gofmt + go vet + unit tests (the pre-push hook runs this)
make lint             # golangci-lint
make fmt              # gofmt -w .
make migrate          # apply pending migrations to the database in .env
make migrate-down     # roll back the last migration
make migrate-create name=create_table_address   # new timestamped up/down SQL files
make migrate-test     # apply pending migrations to the E2E test database (tests/.test.env)
make e2e              # integration tests against the "test" database (run make migrate-test first)
make hooks            # once after cloning: enable the pre-push hook
```

## Architecture

```
main.go                  config -> logger -> db -> server.Initialize() -> Run()
app/
├── config/              env config struct (caarlos0/env + godotenv)
├── db/                  GORM singleton, pool settings, retry on startup
├── logger/              zap JSON logger (global logger.Log)
├── middlewares/         RequestLogger, ResponseLogger, ParseAndValidateRequest[T]
├── errorhandler/        CustomError, CustomErrorHandler, PanicRecovery, validation error mapping
├── redactor/            hides secrets before anything is logged
├── typeParser/          GetContextData[T]: logTrace + parsed body from the Gin context
├── entities/            shared types (LogTrace, RequestLog, ResponseLog)
├── health/routes/       GET /health
├── server.go            Gin engine, middleware chain, graceful shutdown
└── users/               one module = one entity
    ├── routes/          route registration only
    ├── handlers/        parse context -> call service -> write response
    ├── services/        business logic, transactions
    ├── repository/      GORM queries only
    ├── models/          GORM structs
    └── entities/        request and response DTOs
cmd/migrate/             golang-migrate runner (up, down, version, create)
migrations/              NNNN_name.up.sql / .down.sql
tests/                   .test.env, testdata/*.sql, e2e/<feature>/
```

**Middleware order** (`server.go`): `PanicRecovery` -> `RequestLogger` -> `ResponseLogger` -> `CustomErrorHandler`.

## Layer rules

| Layer | Does | Never does |
| --- | --- | --- |
| Route | Registers path, `ParseAndValidateRequest[T](...)` and the handler | Logic |
| Handler | Read the input, call the service, `c.Error(err)` or `c.IndentedJSON(code, body)` | Business rules, DB access |
| Service | Business logic, builds models, orchestrates repositories, owns transactions | Gin types (`*gin.Context`) |
| Repository | GORM queries, maps DB errors to `CustomError` | Business decisions |
| Model | Struct with `gorm:"column:..."` tags and `TableName()` | Logic |
| Entity (DTO) | Request and response shapes with `json` and `binding` tags | DB tags |

Layers call downwards only: route -> handler -> service -> repository. Never skip a layer.

## Coding rules

- **Services, handlers and repositories are structs with an `Init...()` constructor** that wires the next layer down.
  Each also has a `New...(dependency)` constructor that takes an interface, so tests can pass a fake.
- **Define the interface where it is used** (the service defines what it needs from the repository, the handler
  defines what it needs from the service). Keep interfaces to the methods actually called.
- **Return `(*Result, *errorhandler.CustomError)`** from services and repositories. Never return a raw `error` upwards.
- **Early returns.** No `else` after a return. Keep functions short and single-purpose; extract a named function
  for each distinct step.
- **Meaningful names.** `userRepo`, `phoneNumber`, `duplicateError`. Never `u`, `r2`, `tmp`, `data`.
  Receivers are one letter (`s *UserService`, `r *UserRepository`, `h *UserHandler`).
- **Exported names** `PascalCase`, unexported `camelCase`, constants `SCREAMING_SNAKE_CASE`. Booleans start with `Is` or `Has`.
- **Constants for discriminators.** No raw strings like `"HOME"` in logic. Use struct-based enums:
  ```go
  type AddressType struct{ HOME, WORK string }
  var ADDRESS_TYPE = &AddressType{HOME: "HOME", WORK: "WORK"}
  ```
- **No DB call in a loop.** Collect the ids, query once with `Where("id IN ?", ids)`, map in memory.
- **Time:** never `time.Now()` bare in business code. Use an explicit zone (`time.Now().UTC()`, or load `Asia/Kolkata`).
  `time/tzdata` is already imported in `main.go`.
- **snake_case** for JSON fields and DB columns. Go field names stay `PascalCase` with `json:"snake_case"` tags.
- **Never `panic`** outside `main`. `PanicRecovery` is a safety net, not error handling.
- **Never log secrets.** Always log through `logger.Log` with structured zap fields, never `fmt.Sprintf` in the message.
  Anything that may carry user data goes through `redactor.RedactSensitiveData` first.

## Reading the request

| Request | Route middleware | In the handler |
| --- | --- | --- |
| Body (POST, PUT, PATCH) | `ParseAndValidateRequest(Dto{})` | `typeParser.GetContextData[Dto](c)` returns `logTrace, body, ok` |
| Query (GET list) | `ParseAndValidateQuery(Dto{})` | `typeParser.GetQueryData[Dto](c)` returns `logTrace, query, ok` |
| Path only (GET one, DELETE) | none | `typeParser.GetLogTrace(c)` and `c.Param("address_id")` |

If `ok` is false the helper has already written the response, so the handler just returns.
Query DTO fields carry both tags: `form:"user_id" json:"user_id" binding:"required,uuid"`.
Validate a path id inside the service, for example with `uuid.Parse`, and return a `REQUEST_VALIDATION_ERROR` 400
through `errorhandler.Create` when it is not a UUID.

## Validation (request DTOs)

Add `binding` tags to the DTO. `ParseAndValidateRequest[T]` does the rest and answers with a 400.

```go
type CreateUserRequest struct {
	FullName    string       `json:"full_name"    binding:"required,min=10"`
	PhoneNumber *PhoneNumber `json:"phone_number" binding:"required"`
}
```

- Use a **pointer** for a nested object that is required (`*PhoneNumber`). With a plain struct, `required` cannot tell
  "missing" from "empty", and you get errors for each inner field instead of `phone_number is required`.
- Unknown JSON fields are rejected (like `additionalProperties: false`). The message is `<field> is not allowed`.
- Supported tags with readable messages: `required`, `min`, `max`, `len`, `gt`, `gte`, `lt`, `lte`, `oneof`, `email`, `uuid`.
  For any other tag, add a case to `getValidationErrorMsg` in `app/errorhandler/validationError.go` and a test.

## Errors

One response shape for every error:

```json
{ "errors": [ { "code": "REQUEST_VALIDATION_ERROR", "message": "full_name is required", "property": "full_name" } ] }
```

- Create errors with the constructors only: `errorhandler.Create(&InputErrorObj{...})`, `CreateBadRequestError`,
  `CreateNotFoundError`, `CreateInternalServerError`, `CreatePreconditionFailedError`. Never build a `CustomError` by hand.
- The repository maps database errors (`gorm.ErrDuplicatedKey` -> 409 `UNIQUE_KEY_VIOLATION`). Log the original error,
  return a safe message.
- The handler calls `c.Error(err)` and returns. `CustomErrorHandler` writes the response.
  Any other error type becomes a 500 `INTERNAL_SERVER_ERROR` and is logged. The client never sees the real message.
- Put new error code strings in constants, one place per module.

## Database and migrations

- `db.GetAppDB()` is the only way to get a `*gorm.DB`. Never open another connection.
- GORM logs queries as `$1, $2` (parameterized), so values never reach the logs.
- **Schema changes are migrations, never `AutoMigrate`.** `make migrate-create name=...` creates the pair of files.
  Write the `up` and the `down`. Never edit a migration that was already applied: add a new one.
- Multi-row or multi-table writes use a transaction (`db.Transaction(func(tx *gorm.DB) error {...})`) in the service layer.
  Publish events only after the commit.

## Logging

- Every request gets an `x-request-id` (generated when missing, returned in the response header).
  Trace headers are collected into `logTrace` and passed to every service and repository call.
- Request and response are logged by middleware with redacted headers, query values and bodies.
  The request body is repeated in the response log only when `LOG_REQUEST_BODY_IN_RESPONSE=true`.
- `/health` is not logged.
- To hide a new secret key, add it to `sensitiveKeys` in `app/redactor/redactor.go` and add a test.

## Graceful shutdown

`App.Run()` handles SIGTERM and SIGINT: it stops accepting connections, lets in-flight requests finish
(up to `SHUTDOWN_TIMEOUT_IN_MS`, default 10000), then closes the DB pool. A second signal exits at once.
Anything that holds a resource (a client, a pool) must be closed in `shutdownGracefully` in `app/server.go`.

## Testing

### Unit tests
- `*_test.go` next to the code. Table-driven when there are many cases. Names read as sentences:
  `TestCreateUser_ReturnsTheRepositoryError`.
- Services: pass a **fake** that implements the small interface. Handlers: build a Gin router with
  `ParseAndValidateRequest`, `CustomErrorHandler` and a fake service, then use `httptest`.
- Set `logger.Log = zap.NewNop()` in tests that run code which logs. Use `zaptest/observer` to assert on log lines.
- No database in unit tests.

### Integration (E2E) tests
Real app, real PostgreSQL, real HTTP via `httptest.NewServer`. Layout:

```
tests/
├── .test.env               # test DB settings (DB_NAME=test), separate from .env
├── testdata/seed.sql       # fixed-id rows, one transaction
├── testdata/teardown.sql   # deletes by explicit id or name prefix, child tables first, never TRUNCATE
└── e2e/<feature>/
    ├── setup_test.go       # TestMain: InitServer, m.Run, TeardownServer
    ├── <feature>_test.go
    └── __mocks__/<scenario>.response.mock.json   # golden files
```

Prerequisite: an existing PostgreSQL database named `test` (or ending in `_test`) with the latest migrations:
`make migrate-test`. The tests never change the schema and stop with a clear message when migrations are pending.
They refuse to run on any other database name.

Rules:
1. Every test gets its own data. Use a prefix (`e2e-user-`) plus a random suffix so teardown can delete by pattern.
2. Never share mutable state between tests. `t.Parallel()` inside a package is fine; packages run one after another.
3. Check the database, not only the response (`testutil.QueryString`). Helpers: `PostJSON`, `PatchJSON`, `GetJSON`,
   `DeleteJSON`, or `RequestJSON(t, method, path, body)`. After a rejected request, check nothing was written.
4. Error and list responses are compared with golden files through `testutil.AssertJSONEqual`
   (arrays are compared without order). Use `AssertJSONEqualIgnoringKeys` for generated ids and timestamps.
5. Add the seed rows to `seed.sql` and their deletes to `teardown.sql` in the same change.

## Copy these examples

| You are adding | Copy this |
| --- | --- |
| A module | `app/users/` (all layers) |
| A route | `app/users/routes/routes.go` |
| A handler | `app/users/handlers/createUser.go` |
| A service | `app/users/services/createUser.go` |
| A repository function | `app/users/repository/users.go` |
| A request DTO | `app/users/entities/createUser.go` |
| A migration | `migrations/20240101000000_create_table_user.up.sql` and `.down.sql` |
| A service unit test | `app/users/services/createUser_test.go` |
| A handler unit test | `app/users/handlers/createUser_test.go` |
| An E2E test | `tests/e2e/users/` |

## Recipe: add a new endpoint

1. Request and response DTOs in `entities/` with `json` and `binding` tags.
2. A migration if the schema changes (`make migrate-create name=...`), then `make migrate` and `make migrate-test`.
3. Model in `models/` (new table only).
4. Repository function, mapping DB errors to `CustomError`.
5. Service method (add it to the small interface the handler uses).
6. Handler method, then the route in `routes/routes.go` with `ParseAndValidateRequest`.
7. For a new module, register `InitializeRoutes` in `app/server.go`.
8. Unit tests for the service and the handler.
9. E2E: seed rows, teardown deletes, test, golden files.
10. `make fmt`, `make check`, `make migrate-test`, `make e2e`.

## Definition of done

- [ ] `make fmt` leaves no changes and `make check` passes
- [ ] `make e2e` passes (after `make migrate-test`) when an endpoint, validation, migration or error changed
- [ ] Layers respected, no `*gin.Context` in services, no logic in handlers or repositories
- [ ] Errors created with the `errorhandler` constructors, none returned as raw `error`
- [ ] No secret can reach a log line
- [ ] No DB call in a loop, multi-row writes in a transaction
- [ ] New migration instead of an edited one, with a working `down`
- [ ] Unit tests for new services and handlers, E2E for new endpoints, teardown removes everything created

## Known gaps

- No Swagger/OpenAPI generation yet.
- `/health` does not check the database.
- No pagination helper yet. When you add a list endpoint, add a shared one rather than copying offset/limit code.
- The Dockerfile still builds with Go 1.21.6.
