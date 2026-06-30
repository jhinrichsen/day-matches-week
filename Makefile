.POSIX:

GO ?= go

BINARY = day-matches-week
MAIN = ./cmd/day-matches-week
PKGS = ./...
COVERAGE_OUT = coverage.out
COVERAGE_XML = coverage.xml

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*##' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-16s %s\n", $$1, $$2}'

.PHONY: all
all: build ## Build the demo CLI

.PHONY: build
build: ## Build the demo CLI
	$(GO) build -o $(BINARY) $(MAIN)

.PHONY: run
run: ## Run the demo CLI
	$(GO) run $(MAIN)

.PHONY: test
test: ## Run tests
	$(GO) test -v $(PKGS)

.PHONY: tidy
tidy: ## Check formatting, vet, and lint Go code
	test -z "$$(gofmt -l .)"
	$(GO) vet $(PKGS)
	$(GO) run github.com/golangci/golangci-lint/cmd/golangci-lint@latest run

.PHONY: coverage
coverage: ## Generate coverage artifacts
	$(GO) test -coverprofile=$(COVERAGE_OUT) -covermode=count $(PKGS)
	$(GO) tool cover -func=$(COVERAGE_OUT)
	$(GO) run github.com/boumenot/gocover-cobertura@latest < $(COVERAGE_OUT) > $(COVERAGE_XML)

.PHONY: clean
clean: ## Remove build artifacts
	rm -f $(BINARY)
	rm -f $(COVERAGE_OUT) $(COVERAGE_XML)
	$(GO) clean
