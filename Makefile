.PHONY: air run build test lint fmt check hooks migrate migrate-down migrate-create migrate-test e2e

# Run development server with air (hot reload)
air:
	air

run:
	go run main.go

build:
	go build -o ./tmp/main .

# Unit tests (everything except tests/e2e) with coverage
test:
	go test -count=1 -cover $$(go list ./... | grep -v /tests/e2e)

fmt:
	gofmt -w .

lint:
	golangci-lint run

# Fast checks used by the pre-push hook: formatting, vet and unit tests
check:
	@test -z "$$(gofmt -l .)" || (echo "Run make fmt. Unformatted files:"; gofmt -l .; exit 1)
	go vet ./...
	$(MAKE) test

# Enable the git hooks in .githooks (run once after cloning)
hooks:
	git config core.hooksPath .githooks

# Database migrations (golang-migrate). Settings come from .env
migrate:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

# make migrate-create name=create_table_address
migrate-create:
	go run ./cmd/migrate create $(name)

# Migrate the E2E test database (tests/.test.env). Run before make e2e
migrate-test:
	go run ./cmd/migrate -env tests/.test.env up

# Run E2E tests against the test database (tests/.test.env)
e2e:
	go test -v -count=1 ./tests/e2e/...
