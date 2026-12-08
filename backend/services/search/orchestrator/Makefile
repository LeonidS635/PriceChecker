# orchestrator
#
# Usage:
#   make help       — list targets
#   make proto-gen  — generate Go stubs
#   make mocks-gen  — generate test mocks
#   make test       — run unit tests
#   make test-e2e   — run isolated end-to-end tests
#   make test-integration — run isolated Redis integration tests

PROTO_DIR := api/proto
PB_DIR    := pkg/pb
PROTO_SRC := $(PROTO_DIR)/orchestrator/orchestrator.proto
MOCKERY_VERSION := v3.9.2
MOCKERY ?= mockery

.PHONY: help proto-gen mocks-gen test test-e2e test-integration

help:
	@echo "orchestrator targets:"
	@echo "  make proto-gen   Generate Go/gRPC code from .proto into $(PB_DIR)"
	@echo "  make mocks-gen   Generate mocks using mockery $(MOCKERY_VERSION)"
	@echo "  make test        Run unit tests with the race detector and shuffled order"
	@echo "  make test-e2e    Run end-to-end tests with Redis, NATS and the orchestrator"
	@echo "  make test-integration  Run integration tests with Redis"
	@echo ""
	@echo "  Extra test flags can be passed through E2E_ARGS or INTEGRATION_ARGS:"
	@echo "    make test-e2e E2E_ARGS='-test.run TestResumeSearch'"
	@echo "    make test-integration INTEGRATION_ARGS='-test.run TestRepository_AppendResult'"

# Generates *.pb.go and *_grpc.pb.go
proto-gen:
	@mkdir -p $(PB_DIR)
	protoc \
		-I $(PROTO_DIR) \
		--go_out=$(PB_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(PB_DIR) --go-grpc_opt=paths=source_relative \
		$(PROTO_SRC)

mocks-gen:
	@test "$$($(MOCKERY) version)" = "$(MOCKERY_VERSION)" || \
		(echo "Install mockery $(MOCKERY_VERSION) or set MOCKERY to its executable"; exit 1)
	$(MOCKERY) --config .mockery.yml

test:
	go test -race -shuffle=on ./...

test-e2e:
	@set -eu; \
	project="orchestrator-e2e-$$$$"; \
	compose() { docker compose --env-file /dev/null -p "$$project" -f tests/compose.e2e.yml "$$@"; }; \
	cleanup() { \
		result=$$?; \
		trap - EXIT INT TERM; \
		if [ "$$result" -ne 0 ]; then compose logs --no-color || true; fi; \
		compose down --timeout 5 --volumes --rmi local || { \
			if [ "$$result" -eq 0 ]; then result=1; fi; \
		}; \
		exit "$$result"; \
	}; \
	trap cleanup EXIT; \
	trap 'exit 130' INT; \
	trap 'exit 143' TERM; \
	compose build orchestrator tests; \
	compose run --rm -T tests -test.v -test.shuffle=on -test.timeout=2m $(E2E_ARGS)

test-integration:
	@set -eu; \
	project="orchestrator-integration-$$$$"; \
	compose() { docker compose --env-file /dev/null -p "$$project" -f tests/compose.test.yml "$$@"; }; \
	cleanup() { \
		result=$$?; \
		trap - EXIT INT TERM; \
		if [ "$$result" -ne 0 ]; then compose logs --no-color || true; fi; \
		compose down --timeout 5 --volumes --rmi local || { \
			if [ "$$result" -eq 0 ]; then result=1; fi; \
		}; \
		exit "$$result"; \
	}; \
	trap cleanup EXIT; \
	trap 'exit 130' INT; \
	trap 'exit 143' TERM; \
	compose build tests; \
	compose run --rm -T tests -test.v -test.shuffle=on -test.timeout=1m $(INTEGRATION_ARGS)
