.PHONY: all build test test-race test-coverage test-e2e lint check fmt generate

# Nix's gotools package sets GOTOOLDIR to a path built against a different Go
# version than the toolchain auto-downloaded by `go.mod`'s go directive,
# producing "version does not match go tool version" errors. Clear it so Go
# resolves GOTOOLDIR from the active toolchain.
export GOTOOLDIR :=

all: check build

build:
	go build -o bin/gopairdrop ./cmd/gopairdrop

test:
	gotestsum --format testdox ./...

test-race:
	gotestsum --format testdox -- -race ./...

COVERAGE_THRESHOLD ?= 15.0

test-coverage:
	@gotestsum --format testdox -- -coverprofile=coverage.out -covermode=count ./...; \
	COVERAGE=$$(go tool cover -func=coverage.out | grep total: | grep -o '[0-9]*\.[0-9]*'); \
	echo "Coverage: $$COVERAGE%"; \
	OK=$$(echo "$$COVERAGE >= $(COVERAGE_THRESHOLD)" | bc -l); \
	if [ "$$OK" -ne 1 ]; then echo "Coverage $$COVERAGE% is below $(COVERAGE_THRESHOLD)% threshold"; exit 1; fi

lint:
	golangci-lint run ./...
	govulncheck ./...
	go mod tidy -diff

test-e2e: build
	@echo "Running E2E integration tests (requires vhs, ttyd, ffmpeg)..."
	GOPAIRDROP_E2E=1 gotestsum --format testdox -- -timeout 600s -count 1 -p 1 ./test/e2e/...

check: lint test-coverage

fmt:
	goimports -w . && gofmt -w .
