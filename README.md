# Go + Gin Production-Ready Boilerplate

A clean, opinionated starting point for Go services built with **Gin, GORM and PostgreSQL**.

Every new service starts from the same structure, so any engineer can open any service and know where
things live. It also ships with a [`CLAUDE.md`](./CLAUDE.md), so AI coding assistants write code that
follows the same style and standards as the rest of the project.

```
routes  →  handlers  →  services  →  repository  →  PostgreSQL
```

It is the Go twin of the [Fastify boilerplate](https://github.com/bittukr20/fastify-boilerplate): same layers, same
error format, same validation messages, same trace headers, same test approach.

> **New here?** Start with [Quick start](#quick-start), then follow the [reading order](#reading-order-for-newcomers).

---

## Why this repo exists

Without a template, every new service quietly reinvents the same things: folder layout, error handling,
logging, tracing, database setup, migrations. This boilerplate solves them once:

- **Faster start:** from an empty folder to a running, tested endpoint on day one.
- **Consistency:** every service looks the same, so onboarding and code review get easier.
- **Production concerns by default:** validation, one error format, redacted logging, graceful shutdown, CI.
- **AI-friendly:** a detailed `CLAUDE.md` and a reusable prompt describe every convention, so generated code matches your style.

## What is included

- Strict layering: routes, handlers, services, repository, models, DTOs
- One error format for everything: `{"errors":[{"code","message","property"}]}`, built with `CustomError` constructors
- Request validation with readable messages (`phone_number.country_code is required`), unknown fields rejected
- Centralised request and response logging with trace headers, a generated `x-request-id`, and automatic redaction of
  passwords, tokens and OTPs
- Graceful shutdown: in-flight requests finish and the DB pool closes on SIGTERM / SIGINT
- Database migrations with [golang-migrate](https://github.com/golang-migrate/migrate) (plain SQL, `up` and `down`)
- GORM singleton with a connection pool, startup retry and parameterized query logs (no values in the logs)
- Unit tests with fakes, and E2E tests against a real PostgreSQL with seed data and golden files
- `golangci-lint`, a pre-push hook, GitHub Actions CI, a multi-stage Dockerfile (non-root, `scratch` image)
- `sample_claude_prompt.md`: build a whole new entity from a JSON definition

---

## Quick start

**Requirements:** Go 1.21 or later, `make`, and a PostgreSQL database.

```bash
# 1. Configure the environment
cp .env.example .env

# 2. Start PostgreSQL (skip if you already have one). This matches the values in .env.example
docker run --name go-gin-boilerplate-db -p 5432:5432 \
  -e POSTGRES_PASSWORD=mysecretpassword -e POSTGRES_DB=go_gin_boilerplate -d postgres:16

# 3. Create the tables
make migrate

# 4. Run the service (default port 4000)
make run
```

Try it:

```bash
curl localhost:4000/health
# → "I'm alive"

curl -X POST localhost:4000/v1/users \
  -H 'content-type: application/json' \
  -d '{"full_name":"Ravi Kumar Singh","phone_number":{"country_code":"+91","number":"9876543210"}}'
# → 201  {"user_id":"<uuid>"}

curl -X POST localhost:4000/v1/users -H 'content-type: application/json' -d '{"full_name":"short"}'
# → 400  {"errors":[{"code":"REQUEST_VALIDATION_ERROR","message":"full_name must have a minimum of 10 characters","property":"full_name"}, ...]}
```

Hot reload during development: install [air](https://github.com/air-verse/air) and run `make air`.

---

## How a request flows

```
Client
  │
  ▼
PanicRecovery ─ RequestLogger ─ ResponseLogger ─ CustomErrorHandler     (middleware, app/server.go)
  │                 │ builds logTrace, adds x-request-id, logs the redacted request
  ▼
ParseAndValidateRequest[T]  or  ParseAndValidateQuery[T]                (per route)
  │                 │ bad input → 400 in the standard error format, handler never runs
  ▼
Handler    reads the input, calls the service, writes the response
  ▼
Service    business rules, transactions, builds models
  ▼
Repository GORM queries, maps database errors to CustomError
  ▼
PostgreSQL
```

Errors travel back up as `*errorhandler.CustomError`. The handler calls `c.Error(err)`, and `CustomErrorHandler`
writes the response. Any other error type becomes a generic 500 and is logged, the client never sees its message.

---

## Folder structure

```
main.go                      config → logger → db → server → Run
app/
├── config/                  env config struct (caarlos0/env + godotenv)
├── db/                      GORM singleton, pool settings, retry on startup, CloseAppDB
├── logger/                  zap JSON logger
├── middlewares/             request/response logging, body and query validation
├── errorhandler/            CustomError, error middleware, panic recovery, validation messages
├── redactor/                hides secrets before logging
├── typeParser/              reads logTrace and the parsed body or query from the Gin context
├── entities/                shared types (LogTrace, RequestLog, ResponseLog)
├── health/routes/           GET /health
├── server.go                Gin engine, middleware chain, graceful shutdown
└── users/                   one module = one entity (the worked example)
    ├── routes/              route registration only
    ├── handlers/            thin: input → service → response
    ├── services/            business logic and transactions
    ├── repository/          GORM queries only
    ├── models/              GORM structs
    └── entities/            request and response DTOs
cmd/migrate/                 golang-migrate runner (up, down, version, create)
migrations/                  NNNN_name.up.sql / .down.sql
samples/address.json         entity definition used by sample_claude_prompt.md
tests/
├── .test.env                settings for the E2E test database
├── testdata/                seed.sql and teardown.sql
└── e2e/                     testutil and one folder per feature
```

### Reading order for newcomers

1. `main.go` and `app/server.go`: how the app starts, the middleware chain and shutdown
2. `app/users/routes/routes.go`, then `handlers/`, `services/`, `repository/`: one request, top to bottom
3. `app/errorhandler/`: how every error becomes the same response
4. `app/middlewares/requestResponseLogger.go` and `app/redactor/`: what is logged and what is hidden
5. `migrations/` and `cmd/migrate/`
6. The tests next to each file, then `tests/e2e/users/`
7. `CLAUDE.md`: the rules in one place

---

## Commands

| Command | What it does |
| --- | --- |
| `make run` | Start the service |
| `make air` | Start with hot reload |
| `make test` | Unit tests with coverage |
| `make check` | Formatting, `go vet` and unit tests. The pre-push hook runs this |
| `make lint` | `golangci-lint` |
| `make fmt` | `gofmt -w .` |
| `make hooks` | Enable the pre-push hook (once after cloning) |
| `make migrate` | Apply pending migrations to the database in `.env` |
| `make migrate-down` | Roll back the last migration |
| `make migrate-create name=create_table_address` | Create a new timestamped `up` and `down` file |
| `make migrate-test` | Apply pending migrations to the E2E test database (`tests/.test.env`) |
| `make e2e` | Integration tests (run `make migrate-test` first) |

---

## Environment variables

Loaded from the environment, and from `.env` if the file exists. See [`.env.example`](./.env.example).

| Variable | Required | Meaning |
| --- | --- | --- |
| `PORT` | yes | HTTP port |
| `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD` | yes | PostgreSQL connection |
| `DB_MIN_CONNECTION`, `DB_MAX_CONNECTION` | yes | Pool size (idle and open connections) |
| `DB_LOG_LEVEL` | yes | GORM log level: `info`, `warn`, `error` |
| `LOG_LEVEL` | no | App log level: `debug`, `info`, `warn`, `error` (default `info`) |
| `SHUTDOWN_TIMEOUT_IN_MS` | no | Time in-flight requests get to finish on shutdown (default `10000`) |
| `LOG_REQUEST_BODY_IN_RESPONSE` | no | `true` repeats the (redacted) request body in the response log line (default `false`) |

---

## Adding an endpoint

1. Request and response DTOs in `entities/` with `json` and `binding` tags.
2. A migration if the schema changes: `make migrate-create name=...`, then `make migrate` and `make migrate-test`.
3. Repository function, service method, handler method.
4. The route in `routes/routes.go`. A new module registers its `InitializeRoutes` in `app/server.go`.
5. Unit tests for the service and the handler. E2E test with seed data and a golden file.
6. `make fmt`, `make check`, `make e2e`.

`CLAUDE.md` has the full recipe, and `sample_claude_prompt.md` automates all of it.

---

## Working with Claude Code

This repo is set up so an AI assistant can extend it in your team's style.

- [`CLAUDE.md`](./CLAUDE.md) is read by [Claude Code](https://claude.com/claude-code) at the start of every session. It
  describes the architecture, the coding standards, the patterns, and a "definition of done".
- It points to **reference files to copy** for each kind of code: a handler, a service, a repository, a test.
- It tells Claude to finish every task with `make fmt`, `make check`, and the E2E tests when behaviour changed.

**Building a whole new entity?** Use [`sample_claude_prompt.md`](./sample_claude_prompt.md). You give it an
entity definition in JSON (see [`samples/address.json`](./samples/address.json)) and the list of APIs you
need, and Claude builds the migration, model, DTOs, repository, service, handler, routes and tests. It also
has short prompts for small changes such as adding a field or an endpoint.

For small, one-off requests, try prompts like:

```
Add GET /v1/users/:user_id. Follow CLAUDE.md.
```
```
Add a "customers" module with create and get endpoints, a migration, and tests. Follow CLAUDE.md.
```

Treat Claude's output like any teammate's: lint, the tests and code review still decide what ships.

---

## Tests

### Unit tests

```bash
make test
```

Services and handlers are tested with small fakes (the layer below is an interface), so no database is needed.
Logging is tested with a `zaptest/observer`, including a test that proves secrets never reach a log line.

### Integration (E2E) tests

The integration tests run the **real app against a real PostgreSQL database**, send real HTTP requests to it, and
check both the responses and what was written to the database.

**Prerequisites**

1. An existing PostgreSQL database named `test` (for example `createdb test`), configured in `tests/.test.env`.
2. **The latest migrations applied to it.** The tests never change the schema. Run this before the tests, and again
   whenever you add a migration:

```bash
make migrate-test     # same as make migrate, but against the database in tests/.test.env
make e2e              # seed data, run the tests, clean up
```

If migrations are pending, the tests stop at the start and tell you to run `make migrate-test`.

**How it works**

- Each test package has a `TestMain` that calls `testutil.InitServer()` (remove stale data, seed, start the app with
  `httptest.NewServer`) and `testutil.TeardownServer()` (remove the data again).
- Seed rows have fixed ids. Teardown deletes them by explicit id or name prefix, child tables first, never `TRUNCATE`.
- Expected error and list responses live in **golden files**: `tests/e2e/<feature>/__mocks__/*.response.mock.json`.
  Arrays are compared without order.
- Packages run one after another because they share one database. Tests use unique names, so they never clash.
- **Safety:** the tests refuse to run unless the connected database is named `test` or ends with `_test`, so they can never
  wipe a development database.

---

## Logging

- Every request gets an `x-request-id` (kept from the caller, or generated). It is returned in the response header.
- Trace headers are collected into `logTrace` and passed to every service and repository call:
  `x-request-id` (one request in one service), `x-b3-traceid` (one request across all services),
  `x-user-journey-id` (one user journey from the app or web), plus channel, device and app version.
- Request log: path only (no query string), redacted headers, redacted query values, redacted body.
- Response log: status, time in ms and the redacted response body. The request body is repeated here only when
  `LOG_REQUEST_BODY_IN_RESPONSE=true`.
- Redaction hides the value of keys such as `password`, `otp`, `pin`, `token`, `secret`, `api_key`, `authorization` and `cookie`
  at any depth, without changing the data. Edit `sensitiveKeys` in `app/redactor/redactor.go` to add more.
- `/health` is not logged.

---

## Graceful shutdown

On `SIGTERM` or `SIGINT` the service:

1. stops accepting new connections,
2. lets in-flight requests finish, up to `SHUTDOWN_TIMEOUT_IN_MS` (default 10 seconds),
3. closes the database pool,
4. exits.

A second signal exits immediately. In Kubernetes, keep `terminationGracePeriodSeconds` above `SHUTDOWN_TIMEOUT_IN_MS`.

---

## Design decisions

| Decision | Why |
| --- | --- |
| Services and handlers depend on small interfaces | Unit tests pass a fake, with no mocking library |
| Services and repositories return `*CustomError`, never a raw `error` | Every layer speaks the same error language, and the status code travels with the error |
| One error format, built by constructors | Every API returns errors in the same shape, in Go and in the Fastify boilerplate |
| Validation lives in `binding` tags on the DTO | The rules sit next to the fields, and the middleware turns failures into readable messages |
| Migrations are plain SQL files, never `AutoMigrate` | Schema changes are reviewed, versioned and reversible |
| GORM logs parameterized queries | A failed or slow query never writes user data to the logs |
| E2E tests do not migrate the schema | The test database is migrated the same way as every other database |
| Packages run sequentially in E2E | They share one database, so seed and teardown never overlap |

---

## Project status

This is a learning and starter project. Fork it, rename `users/` to your own domain, and delete what you do not need.

Not included yet: Swagger / OpenAPI generation, a database check on `/health`, a shared pagination helper.

---

## License

[MIT](./LICENSE) © 2026 bittukr20
