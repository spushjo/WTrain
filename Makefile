# The single entry point; each CI job runs exactly one target (08-git-and-ci.md, "Makefile targets").
SHELL := /bin/bash
.DEFAULT_GOAL := help

PYTHON ?= python3
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null)
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOFUMPT := go run mvdan.cc/gofumpt@v0.12.0
ACTIONLINT := go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0
GO_BUILD_FLAGS = -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)"
DIST := internal/web/dist
# bin/wtrain.exe on Windows, where a file without .exe cannot be started.
BIN = bin/wtrain$(shell go env GOEXE)
SH_FILES := $(shell git ls-files 'install.sh' 'deploy/*.sh' 'frontend/.husky/*')
GENERATED := internal/web/openapi/openapi.json frontend/src/shared/api/generated/types.ts frontend/src/shared/api/generated/zod.ts
# install.sh installs these from the Linux tarballs.
SYSTEMD_UNITS := wtrain.service wtrain-backup.service wtrain-backup.timer
RELEASE_PLATFORMS := linux/amd64 linux/arm64 linux/armv7 darwin/amd64 darwin/arm64 windows/amd64

# Runs every Fuzz* target of every package for $(1).
fuzz-all = for pkg in $$(go list ./...); do \
		for fn in $$(go test -list '^Fuzz' $$pkg | grep '^Fuzz'); do \
			go test -run '^$$' -fuzz "^$$fn$$" -fuzztime $(1) $$pkg || exit 1; \
		done; \
	done

.PHONY: help deps dist-stub gen gen-check dev build-fe build build-storybook test test-go test-fe race fuzz-smoke fuzz-long migration-test lint lint-go lint-fe lint-css lint-sh format format-check typecheck e2e a11y reference-check spec-check verify vulncheck audit-fe release-artifacts install-test docker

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

gen: dist-stub ## OpenAPI document, TypeScript types and Zod schemas from the route registry (ADR-0015)
	go run ./tools/openapigen

gen-check: gen ## Fail with the diff if make gen changed or added a generated file
	@git ls-files --error-unmatch $(GENERATED) > /dev/null
	git diff --exit-code -- $(GENERATED)

dev: dist-stub ## Go server on :8484 with WTRAIN_DEV=true and Vite on :5173 proxying /api and /healthz
	trap 'kill 0' EXIT; WTRAIN_DEV=true go run ./cmd/wtrain run & cd frontend && npm run dev

build-fe: ## Vite build of frontend/ into internal/web/dist
	cd frontend && npm run build

build: build-fe ## Build the frontend, then bin/wtrain with CGO_ENABLED=0
	CGO_ENABLED=0 go build $(GO_BUILD_FLAGS) -o $(BIN) ./cmd/wtrain

build-storybook: ## storybook build (compile-checks every story)
	cd frontend && npm run build-storybook

test-go: dist-stub ## Go tests in random order
	go test -shuffle=on -count=1 ./...

test-fe: ## Vitest: the unit and Storybook projects (needs npx playwright install chromium)
	cd frontend && npm test

test: test-go test-fe ## Go and frontend tests

race: dist-stub ## Go tests with the race detector (needs gcc)
	CGO_ENABLED=1 go test -race -shuffle=on -count=1 ./...

fuzz-smoke: dist-stub ## Each Fuzz* target for 20 s
	@$(call fuzz-all,20s)

fuzz-long: dist-stub ## Each Fuzz* target for 10 min
	@$(call fuzz-all,10m)

migration-test: dist-stub ## Migration upgrade tests from an empty database and every testdata/migrations/v*.db
	go test -count=1 -run TestUpgrade ./internal/database/migrations/

lint: lint-go lint-fe lint-css lint-sh ## Every linter

lint-go: dist-stub ## golangci-lint v2.16.0
	$(GOLANGCI_LINT) run

lint-fe: ## ESLint, then Steiger (Feature-Sliced Design, ADR-0019)
	cd frontend && npm run lint

lint-css: ## Stylelint over .css and .vue, then check-styles.mjs (component styles, ADR-0020)
	cd frontend && npm run lint:css

lint-sh: ## shellcheck over the shell scripts and hooks, then actionlint over the workflows
	shellcheck --severity=style $(SH_FILES)
	$(ACTIONLINT)

format: ## Rewrite Go with gofumpt and the frontend with Prettier
	$(GOFUMPT) -w .
	cd frontend && npm run format

format-check: ## gofumpt and Prettier must have nothing to reformat
	@out="$$($(GOFUMPT) -l .)"; if [ -n "$$out" ]; then echo "gofumpt would reformat:"; echo "$$out"; exit 1; fi
	cd frontend && npm run format:check

typecheck: ## vue-tsc over the app, the service worker and the Node-side config and e2e files
	cd frontend && npm run typecheck

e2e: build ## Playwright against the built binary on a temp data dir
	cd frontend && npm run e2e

a11y: build ## axe over every route in both themes at 390 and 1280 px, against the built binary
	cd frontend && npm run a11y

reference-check: ## The fixture and reference.json match their scripts
	$(PYTHON) tools/reference/make_history.py --check
	$(PYTHON) tools/reference/reference.py --check

spec-check: ## Scripted checks of the spec package, Mermaid included
	$(PYTHON) tools/speccheck/speccheck.py --mermaid

verify: gen-check reference-check spec-check lint format-check typecheck test build build-storybook e2e ## The gate before every push meant for review

vulncheck: dist-stub ## govulncheck v1.11.0 over the Go code
	$(GOVULNCHECK) ./...

audit-fe: ## npm audit of the frontend's runtime packages
	cd frontend && npm audit --omit=dev --audit-level=high

release-artifacts: build-fe ## Release archives (Linux ones with the systemd units) and SHA256SUMS in bin/release (VERSION=v1.2.3)
	rm -rf bin/release
	@set -e; for p in $(RELEASE_PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; goarch=$$arch; goarm=; exe=wtrain; \
		if [ "$$arch" = armv7 ]; then goarch=arm; goarm=7; fi; \
		if [ "$$os" = windows ]; then exe=wtrain.exe; fi; \
		name=wtrain_$(VERSION:v%=%)_$${os}_$$arch; \
		echo "$$name"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$goarch GOARM=$$goarm go build $(GO_BUILD_FLAGS) -o bin/release/$$name/$$exe ./cmd/wtrain; \
		if [ "$$os" = windows ]; then \
			(cd bin/release/$$name && $(PYTHON) -m zipfile -c ../$$name.zip $$exe); \
		elif [ "$$os" = linux ]; then \
			cp $(SYSTEMD_UNITS:%=deploy/systemd/%) bin/release/$$name/; \
			tar -czf bin/release/$$name.tar.gz -C bin/release/$$name $$exe $(SYSTEMD_UNITS); \
		else \
			tar -czf bin/release/$$name.tar.gz -C bin/release/$$name $$exe; \
		fi; \
		rm -r bin/release/$$name; \
	done
	cd bin/release && sha256sum wtrain_* > SHA256SUMS

install-test: RELEASE_PLATFORMS := linux/amd64
install-test: release-artifacts ## install.sh in a debian:13-slim container with systemd: tampered, install, upgrade (needs Docker)
	sh deploy/install-test.sh

docker: ## docker build for the current platform, then deploy/docker-test.sh: the image's checks and docker compose up
	docker build --build-arg VERSION=$(VERSION) --build-arg COMMIT=$(COMMIT) -t wtrain:$(VERSION) .
	sh deploy/docker-test.sh wtrain:$(VERSION)
