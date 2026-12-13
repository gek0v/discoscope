# ==============================================================================
# DiscoScope Makefile (POSIX / Linux / macOS / CI-CD)
# ==============================================================================

APP_NAME := discoscope
BIN_DIR := bin
LDFLAGS := -s -w
CGO_ENABLED := 0

.PHONY: all build vet test release clean help

all: clean vet test build release

build:
	@echo "==> Building local optimized binary..."
	CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -trimpath -o $(APP_NAME) .

vet:
	@echo "==> Running go vet..."
	go vet ./...

test:
	@echo "==> Running full test suite with race detector..."
	go test -v -race ./...

release:
	@echo "==> Creating $(BIN_DIR) directory..."
	@mkdir -p $(BIN_DIR)
	@echo "==> Building Windows amd64..."
	GOOS=windows GOARCH=amd64 CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -trimpath -o $(BIN_DIR)/$(APP_NAME)-windows-amd64.exe .
	@echo "==> Building Linux amd64..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -trimpath -o $(BIN_DIR)/$(APP_NAME)-linux-amd64 .
	@echo "==> Building Linux arm64..."
	GOOS=linux GOARCH=arm64 CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -trimpath -o $(BIN_DIR)/$(APP_NAME)-linux-arm64 .
	@echo "==> Building macOS (Darwin) arm64..."
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -trimpath -o $(BIN_DIR)/$(APP_NAME)-darwin-arm64 .
	@echo "==> Building macOS (Darwin) amd64..."
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -trimpath -o $(BIN_DIR)/$(APP_NAME)-darwin-amd64 .
	@echo "==> Release build complete in $(BIN_DIR)/"

clean:
	@echo "==> Removing generated binaries and artifacts..."
	@rm -rf $(APP_NAME) $(APP_NAME).exe $(BIN_DIR)

help:
	@echo "DiscoScope Build Targets:"
	@echo "  all      - Clean, vet, test, build local binary, and release multi-OS binaries"
	@echo "  build    - Compile local binary for current OS/Arch"
	@echo "  vet      - Run go vet static analysis"
	@echo "  test     - Execute test suite with race detector"
	@echo "  release  - Cross-compile for Windows (amd64), Linux (amd64, arm64), macOS (amd64, arm64)"
	@echo "  clean    - Remove build artifacts"
	@echo "  help     - Show this help message"
