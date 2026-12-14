# The single entry point; each CI job runs exactly one target (08-git-and-ci.md, "Makefile targets").
SHELL := /bin/bash
.DEFAULT_GOAL := help

PYTHON ?= python3
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null)
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOFUMPT := go run mvdan.cc/gofumpt@v0.12.0
DIST := internal/web/dist

.PHONY: help deps dist-stub build test-go lint-go format-check reference-check spec-check verify

help: ## List the targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "} {printf "  %-16s %s\n", $$1, $$2}'

deps: ## Download the Go modules
	go mod download

dist-stub: ## Placeholder frontend so go:embed compiles without a frontend build
	@mkdir -p $(DIST)
	@touch $(DIST)/.gitkeep
	@test -f $(DIST)/index.html || printf '%s\n' '<!doctype html>' '<html lang="en">' \
		'<head><meta charset="utf-8"><base href="/"><title>WTrain</title></head>' \
		'<body><p>WTrain: the frontend is not built yet (make build).</p></body>' '</html>' > $(DIST)/index.html

build: dist-stub ## Build bin/wtrain with CGO_ENABLED=0
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)" -o bin/wtrain .

test-go: dist-stub ## Go tests in random order
	go test -shuffle=on -count=1 ./...

lint-go: dist-stub ## golangci-lint v2.16.0
	$(GOLANGCI_LINT) run

format-check: ## gofumpt must have nothing to reformat
	@out="$$($(GOFUMPT) -l .)"; if [ -n "$$out" ]; then echo "gofumpt would reformat:"; echo "$$out"; exit 1; fi

reference-check: ## The fixture and reference.json match their scripts
	$(PYTHON) tools/reference/make_history.py --check
	$(PYTHON) tools/reference/reference.py --check

spec-check: ## Scripted checks of the spec package, Mermaid included
	$(PYTHON) tools/speccheck/speccheck.py --mermaid

verify: reference-check spec-check lint-go format-check test-go build ## The gate before every push meant for review
