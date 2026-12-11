# Project Settings
APP_NAME=clonecmdr
ENTRY=./cmd/clonecmdr
ICON=internal/assets/Icon.png

# Output Paths
BUILD_DIR=bin
WIN_EXE=$(BUILD_DIR)/$(APP_NAME).exe
LINUX_BIN=$(BUILD_DIR)/$(APP_NAME)

# Version baked into the binary via -ldflags -X. CI passes the version computed
# by semantic-release (make windows VERSION=$APP_VERSION); local builds show "dev".
VERSION ?= dev
VERSION_LDFLAG=-X 'main.version=$(VERSION)'

# Windows resource file: `go build` automatically links any `*.syso` found in
# the main package dir, so parking the resource next to main.go embeds the
# icon into the .exe with no build-flag changes.
WIN_SYSO=cmd/clonecmdr/rsrc_windows_amd64.syso

# UPX packs the already-stripped binary to shrink it further. --best --lzma is
# the smallest setting; the step is skipped (with a warning) when upx isn't
# installed so a plain build still works. Off by default: a packed exe is unpacked
# into private memory, which the tray service would pay for too. Set SKIP_UPX=0
# to enable packing; override UPX_FLAGS to tune.
UPX_FLAGS ?= --best --lzma
SKIP_UPX ?= 1
ifeq ($(SKIP_UPX),1)
define upx_pack
	@echo "==> Skipping UPX compression (SKIP_UPX=1)"
endef
else
define upx_pack
	@if command -v upx >/dev/null 2>&1; then \
		echo "==> Compressing $(1) with UPX..."; \
		upx $(UPX_FLAGS) $(1); \
	else \
		echo "==> upx not found; skipping compression of $(1)"; \
	fi
endef
endif

.PHONY: all windows linux clean

# Build both Linux and Windows binaries
all: linux windows

# 1. Build native Linux binary (CGO, needs a C compiler and Fyne's GL/X11 headers)
linux:
	@echo "==> Building Linux binary..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=1 \
	go build -buildvcs=false -trimpath -ldflags="-s -w $(VERSION_LDFLAG)" -o $(LINUX_BIN) $(ENTRY)
	$(call upx_pack,$(LINUX_BIN))
	@echo "Done: $(LINUX_BIN)"

# Generate the Windows resource (.syso) that embeds Icon.png as the .exe icon.
# go-winres accepts PNG directly (no ICO conversion needed). It's fetched on
# demand so contributors don't need to install anything extra up-front.
$(WIN_SYSO): $(ICON)
	@echo "==> Embedding $(ICON) as Windows .exe icon..."
	@command -v go-winres >/dev/null 2>&1 || go install github.com/tc-hib/go-winres@latest
	go-winres simply --arch amd64 --icon $(ICON) --out cmd/clonecmdr/rsrc

# 2. Build Windows .exe with Fyne GUI (MinGW Cgo cross-compilation)
windows: $(WIN_SYSO)
	@echo "==> Building Windows .exe binary..."
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc \
	go build -buildvcs=false -trimpath -ldflags="-H windowsgui -s -w $(VERSION_LDFLAG)" -o $(WIN_EXE) $(ENTRY)
	$(call upx_pack,$(WIN_EXE))
	@echo "Done: $(WIN_EXE)"

# Clean build artifacts
clean:
	@rm -rf $(BUILD_DIR) $(WIN_SYSO) *.syso
	@echo "Cleaned build artifacts."
