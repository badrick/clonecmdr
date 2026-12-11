# Windows + Linux builder for clonecmdr (Fyne GUI, CGO; MinGW for Windows).
#
# Build and push by hand:
#   echo $GHCR_TOKEN | docker login ghcr.io -u badrick --password-stdin
#   docker build -t ghcr.io/badrick/clonecmdr-builder:latest .
#   docker push ghcr.io/badrick/clonecmdr-builder:latest
#
# Keep the golang tag in sync with the `go` directive in go.mod.
# Debian (glibc) so the Linux binary runs on common distros; trixie because
# bookworm has no upx-ucl package.
FROM golang:1.27.3-trixie

# gcc-mingw-w64-x86-64 provides x86_64-w64-mingw32-gcc for the Windows CGO
# cross-compile; gcc + libgl1-mesa-dev + xorg-dev + libwayland-dev +
# libxkbcommon-dev are Fyne's native Linux build deps (glfw v3.4 needs Wayland).
# make + git are needed by the Makefile and the CI checkout; upx packs the
# built binaries.
RUN apt-get update && apt-get install -y --no-install-recommends \
        gcc-mingw-w64-x86-64 \
        gcc \
        libgl1-mesa-dev \
        xorg-dev \
        libwayland-dev \
        libxkbcommon-dev \
        make \
        git \
        ca-certificates \
        upx-ucl \
    && rm -rf /var/lib/apt/lists/*

# Pre-install go-winres so `make windows` embeds the .exe icon without a
# per-build `go install`. Installed into $GOPATH/bin, already on PATH.
RUN go install github.com/tc-hib/go-winres@latest

# Fyne pulls in cgo (go-gl/gl); the Makefile also sets this per target, but
# make it the image default so ad-hoc `go build` invocations behave.
ENV CGO_ENABLED=1

# Warm the module + build caches so CI doesn't re-download or re-compile the
# dependency tree on each pipeline. Split into two layers so the expensive
# download+dep-compile is reused until go.mod/go.sum change.
#
# 1. Modules -> /go/pkg/mod (invalidated only when go.mod/go.sum change).
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

# 2. Build cache -> /root/.cache/go-build. Full Windows and Linux builds compile
#    the whole dependency tree (incl. Fyne's cgo objects, the slow part).
#    Go's build cache is content-addressed, so these dep objects stay valid
#    across app-source changes: CI then only recompiles clonecmdr's own packages
#    and relinks. The output binaries are discarded — we keep only the cache.
#    Rebuild/push this image whenever go.sum changes to refresh dep objects.
COPY . .
ARG APP_NAME=clonecmdr
RUN GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc \
        go build -trimpath -o /dev/null ./cmd/${APP_NAME} \
    && GOOS=linux GOARCH=amd64 \
        go build -trimpath -o /dev/null ./cmd/${APP_NAME} \
    && rm -rf /src/*
