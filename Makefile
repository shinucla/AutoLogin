# Build Windows binaries from Linux/WSL (no CGO required).
APP      := autologin
CMD      := ./cmd/autologin
OUT_DIR  := dist
GOOS     := windows
GOARCH   := amd64
BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS  := -s -w -X main.version=$(BUILD_TIME)
# Optional: copy build to Windows after `make windows` (WSL only)
WIN_DEPLOY_DIR ?= /mnt/c/AutoLogin

.PHONY: all windows deploy clean test lint

all: windows

windows:
	@mkdir -p $(OUT_DIR)
	GOOS=$(GOOS) GOARCH=$(GOARCH) CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o $(OUT_DIR)/$(APP).exe $(CMD)
	cp config.json.example $(OUT_DIR)/config.json.example
	cp run.bat $(OUT_DIR)/run.bat
	echo $(BUILD_TIME) > $(OUT_DIR)/VERSION.txt
	@echo "Built $(OUT_DIR)/$(APP).exe version $(BUILD_TIME)"

# Copy dist/* to C:\AutoLogin when /mnt/c is available (no PowerShell needed).
deploy: windows
	@DEST="$(WIN_DEPLOY_DIR)"; \
	if [ ! -d /mnt/c ]; then \
		echo "WSL /mnt/c not found; exe is at $(OUT_DIR)/$(APP).exe only"; \
		exit 1; \
	fi; \
	mkdir -p "$$DEST"; \
	cp $(OUT_DIR)/$(APP).exe $(OUT_DIR)/run.bat $(OUT_DIR)/VERSION.txt "$$DEST/"; \
	if [ -f config.json ]; then cp config.json "$$DEST/"; fi; \
	echo "Deployed to $$DEST"; \
	echo "In PowerShell: cd C:\\AutoLogin && .\\autologin.exe -version"

test:
	go test ./...

lint:
	go vet ./...

clean:
	rm -rf $(OUT_DIR)
