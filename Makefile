# The single entry point; each CI job runs exactly one target (08-git-and-ci.md, "Makefile targets").
SHELL := /bin/bash
.DEFAULT_GOAL := help

PYTHON ?= python3
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null)
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOFUMPT := go run mvdan.cc/gofumpt@v0.12.0
DIST := internal/web/dist
# bin/wtrain.exe on Windows, where a file without .exe cannot be started.
BIN := bin/wtrain$(shell go env GOEXE)

.PHONY: help deps dist-stub dev build-fe build test-go migration-test lint-go lint-fe format format-check typecheck e2e reference-check spec-check verify

help: ## List the targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "} {printf "  %-16s %s\n", $$1, $$2}'

deps: ## Download the Go modules and install the frontend packages
	go mod download
	cd frontend && npm ci

dist-stub: ## Placeholder frontend so go:embed compiles without a frontend build
	@mkdir -p $(DIST)
	@touch $(DIST)/.gitkeep
	@test -f $(DIST)/index.html || printf '%s\n' '<!doctype html>' '<html lang="en">' \
		'<head><meta charset="utf-8"><base href="/"><title>WTrain</title></head>' \
		'<body><p>WTrain: the frontend is not built yet (make build).</p></body>' '</html>' > $(DIST)/index.html

dev: dist-stub ## Go server on :8484 with WTRAIN_DEV=true and Vite on :5173 proxying /api and /healthz
	trap 'kill 0' EXIT; WTRAIN_DEV=true go run . run & cd frontend && npm run dev

build-fe: ## Vite build of frontend/ into internal/web/dist
	cd frontend && npm run build

build: build-fe ## Build the frontend, then bin/wtrain with CGO_ENABLED=0
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)" -o $(BIN) .

test-go: dist-stub ## Go tests in random order
	go test -shuffle=on -count=1 ./...

migration-test: dist-stub ## Migration upgrade tests from an empty database and every testdata/migrations/v*.db
	go test -count=1 -run TestUpgrade ./internal/database/migrations/

lint-go: dist-stub ## golangci-lint v2.16.0
	$(GOLANGCI_LINT) run

lint-fe: ## ESLint, then Steiger (Feature-Sliced Design, ADR-0019)
	cd frontend && npm run lint

format: ## Rewrite Go with gofumpt and the frontend with Prettier
	$(GOFUMPT) -w .
	cd frontend && npm run format

format-check: ## gofumpt and Prettier must have nothing to reformat
	@out="$$($(GOFUMPT) -l .)"; if [ -n "$$out" ]; then echo "gofumpt would reformat:"; echo "$$out"; exit 1; fi
	cd frontend && npm run format:check

typecheck: ## vue-tsc over the app and the Node-side config and e2e files
	cd frontend && npm run typecheck

e2e: build ## Playwright against the built binary on a temp data dir
	cd frontend && npm run e2e

reference-check: ## The fixture and reference.json match their scripts
	$(PYTHON) tools/reference/make_history.py --check
	$(PYTHON) tools/reference/reference.py --check

spec-check: ## Scripted checks of the spec package, Mermaid included
	$(PYTHON) tools/speccheck/speccheck.py --mermaid

verify: reference-check spec-check lint-go lint-fe format-check typecheck test-go build e2e ## The gate before every push meant for review
