.PHONY: all generate update-spec fmt vet lint vuln test build check

GO ?= go
GOLANGCI_LINT ?= golangci-lint
GOVULNCHECK ?= govulncheck

all: check

## Regenerate internal/gen/*_types.go and client/types_gen.go from openapi.json
generate:
	$(GO) run ./cmd/gentypes

## Pull latest openapi.json from OPENWEBUI_URL (default http://localhost:8080) and regenerate types
update-spec:
	./scripts/update-spec.sh

## Format all Go source files and fail if any file was unformatted
fmt:
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted Go files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

## Run go vet across all packages
vet:
	$(GO) vet ./...

## Run golangci-lint (requires golangci-lint v2+)
lint:
	$(GOLANGCI_LINT) run ./...

## Scan for known Go vulnerabilities
vuln:
	$(GOVULNCHECK) ./...

## Build SDK and runnable examples
build:
	$(GO) build ./...
	$(GO) build ./examples/...

## Run full test suite with race detector and coverage
test:
	$(GO) test -race -coverprofile=coverage.out ./...

## Run all local CI checks
check: fmt vet build test
