# Workbench Makefile
# ============================================================

BINARY  := workbench
OUT_DIR := build
LOCAL   := $(OUT_DIR)/$(BINARY)
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

# Go 源码（排除测试文件）
GO_SRC := $(shell find cmd internal -name '*.go' ! -name '*_test.go' 2>/dev/null)

# mattn/go-sqlite3 的 FTS5（混合检索全文索引）需显式启用；
# 所有构建/检查入口统一携带
GO_TAGS := sqlite_fts5

# ============================================================
# 本地构建（每次都重新构建前端 + Go，确保 dist 是最新的）
# ============================================================
# //go:embed frontend/dist 在编译时打包，必须保证 dist 是最新的。
# build 依赖 frontend（phony），每次 make build 都会触发 pnpm build + go build。
.PHONY: build
build: frontend
	@mkdir -p $(OUT_DIR)
	CGO_ENABLED=1 go build -tags "$(GO_TAGS)" -ldflags="$(LDFLAGS)" -o $(LOCAL) ./cmd/workbench/
	@echo "$(BINARY) built -> $(LOCAL)"

.PHONY: run
run: build
	ALLOW_SYMLINK=true ./$(LOCAL)

.PHONY: preview
preview: build
	./$(LOCAL) $(ARGS)

# ============================================================
# 前端构建（Vite + Vue3 + TypeScript）
# ============================================================
frontend/node_modules: frontend/package.json frontend/pnpm-lock.yaml
	cd frontend && pnpm install

.PHONY: frontend
frontend: frontend/node_modules
	cd frontend && pnpm build
	@echo "frontend built -> frontend/dist"

# 一键构建：前端 + Go（前端改动后使用此命令）
.PHONY: all
all: build

# ============================================================
# 质量检查
# ============================================================
.PHONY: vet
vet:
	CGO_ENABLED=1 go vet -tags "$(GO_TAGS)" ./...

.PHONY: lint
lint:
	golangci-lint run ./...

.PHONY: test
test:
	CGO_ENABLED=1 go test -tags "$(GO_TAGS)" ./...

# 桌宠测试（Stage 9.2A，仓库内迁移的 7.1/7.2/7.3/8.2/8.2-R1 核心/UI 测试）
.PHONY: test-pet
test-pet:
	python3 frontend/tests/pet/run_pet_tests.py $(PET_TEST_ARGS)

.PHONY: check
check: vet lint test

# 同步 internal/sqlitevec/sqlite3.h（升级 mattn/go-sqlite3 版本后执行，
# 保证 vendor 头文件与实际链接的 sqlite 版本一致）
.PHONY: sync-vec-headers
sync-vec-headers:
	@V=$$(go list -m -f '{{.Dir}}' github.com/mattn/go-sqlite3) && \
		cp $$V/sqlite3-binding.h internal/sqlitevec/sqlite3.h && \
		echo "synced internal/sqlitevec/sqlite3.h <- $$V/sqlite3-binding.h"

# RAG 索引清理（必须经此入口：file_chunk_fts 需要 sqlite_fts5 build tag，
# 直接 go run 不带 tag 会报 no such module: fts5）
#   make ragclean              # 按排除规则清垃圾
#   make ragclean ARGS=--reset # 全量重置（推倒重建，释放 vec0 惰性删除残留）
.PHONY: ragclean
ragclean:
	CGO_ENABLED=1 go run -tags "$(GO_TAGS)" scripts/ragclean.go $(ARGS)

# ============================================================
# 跨平台构建 + 打包（使用 xgo + Docker）
# ============================================================
.PHONY: build-all
build-all: frontend
	@mkdir -p $(OUT_DIR)
	# windows 目标必须带 NT 版本号：xgo 从 `windows-<ver>` 推导 _WIN32_WINNT，
	# 裸 `windows` 会按 NT 4.0 传 -D_WIN32_WINNT=0x0400，go-sqlite3 的 GetTickCount64 / SRWLock 编译失败
	go install src.techknowlogick.com/xgo@latest
	xgo -tags="$(GO_TAGS)" -ldflags="$(LDFLAGS)" \
		--targets=linux/amd64,linux/arm64,darwin/amd64,darwin/arm64,windows-7/amd64 \
		-out $(OUT_DIR)/$(BINARY)-$(VERSION) ./cmd/workbench/
	@cd $(OUT_DIR) && for f in $(BINARY)-$(VERSION)-*; do \
		newname=$$(echo "$$f" | sed 's/darwin-[0-9.]*-/darwin-/g; s/windows-[0-9.]*-/win-/g; s/amd64/x86_64/g'); \
		if [ "$$f" != "$$newname" ]; then mv "$$f" "$$newname" && echo "  $$f -> $$newname"; fi; \
	done
	$(MAKE) package
	@echo "packages:"
	@ls -lh $(OUT_DIR)/$(BINARY)-$(VERSION)-*.tar.gz $(OUT_DIR)/$(BINARY)-$(VERSION)-*.zip 2>/dev/null || true

.PHONY: package
package:
	./scripts/package.sh $(OUT_DIR) $(BINARY) $(VERSION)

# ============================================================
# run_code 沙箱镜像（ai.code.enabled 时由 run_code 工具拉起）
# ============================================================
SANDBOX_IMAGE ?= cloaks/workbench-sandbox:latest

.PHONY: sandbox-image
sandbox-image:
	docker build -t $(SANDBOX_IMAGE) -f scripts/sandbox/Dockerfile scripts/sandbox
	@echo "sandbox image built -> $(SANDBOX_IMAGE)"

# ============================================================
# 清理
# ============================================================
.PHONY: clean
clean:
	rm -rf $(OUT_DIR) frontend/dist
	@echo "cleaned $(OUT_DIR)/ frontend/dist/"

.PHONY: help
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Build:"
	@echo "  build        编译 Go 二进制（仅 .go 或 frontend/dist 变化时）"
	@echo "  frontend     编译前端"
	@echo "  all          一键构建：前端 + Go"
	@echo ""
	@echo "Run:"
	@echo "  run          构建并启动（ALLOW_SYMLINK=true）"
	@echo "  preview      构建并启动（可传 ARGS=\"--config ...\"）"
	@echo ""
	@echo "Quality:"
	@echo "  vet          运行 go vet"
	@echo "  lint         运行 golangci-lint"
	@echo "  test         运行 go test"
	@echo "  test-pet     运行桌宠测试（仓库内迁移的 7.1/7.2/7.3/8.2/8.2-R1 核心/UI 测试）"
	@echo "  check        一键检查：vet + lint + test"
	@echo ""
	@echo "Release:"
	@echo "  build-all    跨平台编译 + 打包"
	@echo "  package      仅打包已有二进制"
	@echo ""
	@echo "Other:"
	@echo "  sandbox-image  构建 run_code 沙箱镜像（$(SANDBOX_IMAGE)）"
	@echo "  clean        删除 build/ 目录"
	@echo "  help         显示此帮助"
