# lcl - developer tasks. Run `make` (or `make help`) to list every target.

# Fail a recipe when any command in a pipeline fails (a failing `go test | grep`
# must not be masked by the pipe's last command).
SHELL := bash
.SHELLFLAGS := -eu -o pipefail -c

# --- Configuration (override on the command line, e.g. `make cover COVERAGE_THRESHOLD=95`) ---

# golangci-lint binary. Auto-detects the one built with the local Go toolchain
# (a linter built with an older Go cannot read newer export data), falling back
# to the first one found: golangci-lint-v2, then golangci-lint.
GOVERSION := $(shell go env GOVERSION)
GOLANGCI ?= $(shell for b in golangci-lint-v2 golangci-lint; do \
	if command -v $$b >/dev/null 2>&1 && $$b --version 2>/dev/null | grep -q "built with $(GOVERSION)"; then echo $$b; exit; fi; \
	done; \
	for b in golangci-lint-v2 golangci-lint; do \
	if command -v $$b >/dev/null 2>&1; then echo $$b; exit; fi; \
	done)

# Minimum LINE coverage (percent) enforced by `make cover`; CI uses the same gate.
COVERAGE_THRESHOLD ?= 90
# Package path fragments left out of coverage (the demo), as in CI.
COVER_EXCLUDE ?= /cmd/
# gcov2lcov converter, pinned (the CI action installs @latest).
GCOV2LCOV_VERSION ?= v1.1.1
# Formula evaluated by `make lab`; empty runs the demo table.
FORMULA ?=
export FORMULA
# Extra flags for the playground, e.g. `make lab LAB_FLAGS=-python-compat`.
LAB_FLAGS ?=

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "; printf "Usage: make \033[36m<target>\033[0m [VAR=value]\n\nTargets:\n"} \
		/^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@printf '\nVariables (current values):\n'
	@printf '  GOLANGCI            %s\n' '$(GOLANGCI)'
	@printf '  COVERAGE_THRESHOLD  %s\n' '$(COVERAGE_THRESHOLD)'
	@printf '  COVER_EXCLUDE       %s\n' '$(COVER_EXCLUDE)'
	@printf '  FORMULA             %s\n' '$(FORMULA)'

# --- Development ---

.PHONY: tidy
tidy: ## Run go mod tidy
	go mod tidy

.PHONY: format
format: ## Format the code with golangci-lint fmt (gofmt + goimports)
	$(GOLANGCI) fmt ./...

.PHONY: lint
lint: ## Run golangci-lint
	$(GOLANGCI) run ./...

.PHONY: vet
vet: ## Run go vet
	go vet ./...

.PHONY: build
build: ## Build every package
	go build ./...

.PHONY: lab
lab: ## Run the playground; evaluate one formula with FORMULA='SUM(1, 2)' (LAB_FLAGS=-python-compat for Python mode)
	@go run ./cmd/lab $(LAB_FLAGS) $${FORMULA:+"$$FORMULA"}

# --- Tests and coverage ---

.PHONY: tests
tests: ## Run all tests with per-package coverage
	go test ./... -v -cover

.PHONY: race
race: ## Run all tests with the race detector
	go test -race ./...

.PHONY: cover
cover: ## CI-identical coverage gate: fails below COVERAGE_THRESHOLD (line coverage)
	@pkgs="$$(go list ./...)"; \
	for x in $(COVER_EXCLUDE); do pkgs="$$(echo "$$pkgs" | grep -v -- "$$x")"; done; \
	go test -coverprofile=coverage.out $$pkgs | { grep -v 'no test files' || true; }; \
	go tool cover -func=coverage.out > coverage-summary.txt; \
	go run github.com/jandelgado/gcov2lcov@$(GCOV2LCOV_VERSION) -infile=coverage.out -outfile=lcov.info
	@awk -v threshold=$(COVERAGE_THRESHOLD) '\
		/^SF:/ {sf = substr($$0, 4); n = split(sf, p, "/"); dir = (n == 1) ? "(root)" : p[1]; for (i = 2; i < n; i++) dir = dir "/" p[i]} \
		/^DA:/ {split($$0, a, ","); tot[dir]++; all++; if (a[2] != 0) {hit[dir]++; allhit++}} \
		END { \
			for (d in tot) printf "  %-48s %6.1f%%  (%d/%d lines)\n", d, 100 * hit[d] / tot[d], hit[d], tot[d] | "sort"; \
			close("sort"); \
			pct = all ? 100 * allhit / all : 0; \
			printf "\nTotal line coverage: %.2f%% (%d/%d), threshold %s%%\n", pct, allhit, all, threshold; \
			if (pct < threshold) {print "FAIL: coverage is below the threshold"; exit 1} \
			print "OK" \
		}' lcov.info

.PHONY: cover-html
cover-html: ## Write coverage.html from the last coverage.out (run `make cover` first)
	@test -f coverage.out || { echo "coverage.out not found; run 'make cover' first"; exit 1; }
	go tool cover -html=coverage.out -o coverage.html
	@echo "Open coverage.html in a browser."

# --- Quality gates and housekeeping ---

.PHONY: checks
checks: ## Pre-commit checks: format, lint, tidy is clean, tests, coverage gate
	@echo "Running pre-commit checks..."
	$(MAKE) format
	$(MAKE) lint
	@echo "Checking if go.mod is tidy..."
	@cp go.mod go.mod.tmp
	@cp go.sum go.sum.tmp
	@go mod tidy
	@if ! cmp -s go.mod go.mod.tmp || ! cmp -s go.sum go.sum.tmp; then \
		echo "Error: go.mod or go.sum were modified by 'go mod tidy'."; \
		mv go.mod.tmp go.mod; \
		mv go.sum.tmp go.sum; \
		exit 1; \
	fi
	@rm go.mod.tmp go.sum.tmp
	$(MAKE) tests
	$(MAKE) cover
	@echo "All pre-commit checks passed."

.PHONY: install-hooks
install-hooks: ## Use .githooks as the git hooks directory (pre-commit runs `make checks`)
	@chmod +x .githooks/pre-commit
	@git config core.hooksPath .githooks
	@echo "Git hooks installed from .githooks"

.PHONY: clean
clean: ## Remove coverage artifacts
	rm -f coverage.out coverage-summary.txt lcov.info coverage.html test-results.json
