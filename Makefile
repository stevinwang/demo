GO ?= go
BACKEND_DIR := backend
BACKEND_CMD_DIR := $(BACKEND_DIR)/cmd/server
BACKEND_BIN := interview-summary-server

.PHONY: help
help:
	@echo "Usage:"
	@echo "  make backend-test     # 运行后端单元测试"
	@echo "  make backend-run      # 启动后端开发服务器 (:8080)"
	@echo "  make backend-build    # 编译后端二进制到 ./backend/bin/"

.PHONY: backend-test
backend-test:
	cd $(BACKEND_DIR) && $(GO) test ./...

.PHONY: backend-run
backend-run:
	cd $(BACKEND_DIR) && $(GO) run ./cmd/server

.PHONY: backend-build
backend-build:
	cd $(BACKEND_DIR) && mkdir -p bin && $(GO) build -o bin/$(BACKEND_BIN) ./cmd/server

