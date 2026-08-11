# session-manager
#
# Usage:
#   make help  		— list targets
#   make proto-gen  — generate Go stubs

PROTO_DIR := api/proto
PB_DIR    := pkg/pb
PROTO_SRC := $(PROTO_DIR)/session-manager/session_manager.proto

.PHONY: help proto-gen

help:
	@echo "session-manager targets:"
	@echo "  make proto-gen   Generate Go/gRPC code from .proto into $(PB_DIR)"

# Generates *.pb.go and *_grpc.pb.go
proto-gen:
	@mkdir -p $(PB_DIR)
	protoc \
		-I $(PROTO_DIR) \
		--go_out=$(PB_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(PB_DIR) --go-grpc_opt=paths=source_relative \
		$(PROTO_SRC)
