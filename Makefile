.PHONY: all check fmt fmt-check lint test examples failures help

ALL := $(sort $(wildcard examples/*/))
# An example whose folder name ends in -fails must exit with an error on purpose.
FAILING := $(filter %-fails/,$(ALL))
EXAMPLES := $(filter-out %-fails/,$(ALL))

all: check

check: fmt-check lint test examples failures ## Everything CI runs

fmt: ## Format the code
	gofmt -w .

fmt-check: ## Check formatting without changing files
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "Run 'make fmt'."; exit 1; }

lint: ## Run go vet
	go vet ./...

test: ## Run the tests with the race detector
	go test -race -count=1 ./...

examples: ## Run every example that must succeed
	@for example in $(EXAMPLES); do \
		echo "== $$example"; \
		go run ./$$example || exit 1; \
	done

failures: ## Run every example that must fail, and check that it fails
	@for example in $(FAILING); do \
		echo "== $$example (must fail)"; \
		if go run ./$$example; then \
			echo "$$example succeeded, but it must fail"; exit 1; \
		fi; \
	done

help: ## List the commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | sed -E 's/:.*## /\t/'
