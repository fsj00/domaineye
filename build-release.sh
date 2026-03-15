#!/bin/bash

# DomainEye Release Build Script
# 构建多平台版本并打包 tar.gz, deb

set -e

# 版本信息
VERSION=${VERSION:-"1.0.0"}
BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# 构建目录
BUILD_DIR="./build"
DIST_DIR="./dist"
RELEASE_DIR="./release"

# 创建目录
mkdir -p "$BUILD_DIR" "$DIST_DIR" "$RELEASE_DIR"

# 构建标志
LDFLAGS="-s -w -X main.Version=$VERSION -X main.BuildTime=$BUILD_TIME -X main.GitCommit=$GIT_COMMIT"

echo "=========================================="
echo "DomainEye Release Builder"
echo "Version: $VERSION"
echo "Build Time: $BUILD_TIME"
echo "Git Commit: $GIT_COMMIT"
echo "=========================================="

# 运行测试
echo ""
echo "Running tests..."
GOPROXY=https://goproxy.cn,direct go test ./...
if [ $? -ne 0 ]; then
    echo "Tests failed! Aborting build."
    exit 1
fi
echo "All tests passed!"

# 交叉编译多平台
echo ""
echo "Building for multiple platforms..."

# 构建函数
build_component() {
    local component=$1
    local goos=$2
    local goarch=$3
    local output=$4
    
    echo "Building $component for $goos/$goarch..."
    GOOS=$goos GOARCH=$goarch GOPROXY=https://goproxy.cn,direct go build -ldflags "$LDFLAGS" -o "$output" "cmd/$component/main.go"
}

# Linux AMD64
build_component "api" "linux" "amd64" "$BUILD_DIR/domaineye-api-linux-amd64"
build_component "worker" "linux" "amd64" "$BUILD_DIR/domaineye-worker-linux-amd64"
build_component "scheduler" "linux" "amd64" "$BUILD_DIR/domaineye-scheduler-linux-amd64"

# Linux ARM64
build_component "api" "linux" "arm64" "$BUILD_DIR/domaineye-api-linux-arm64"
build_component "worker" "linux" "arm64" "$BUILD_DIR/domaineye-worker-linux-arm64"
build_component "scheduler" "linux" "arm64" "$BUILD_DIR/domaineye-scheduler-linux-arm64"

# Darwin AMD64
build_component "api" "darwin" "amd64" "$BUILD_DIR/domaineye-api-darwin-amd64"
build_component "worker" "darwin" "amd64" "$BUILD_DIR/domaineye-worker-darwin-amd64"
build_component "scheduler" "darwin" "amd64" "$BUILD_DIR/domaineye-scheduler-darwin-amd64"

# Darwin ARM64
build_component "api" "darwin" "arm64" "$BUILD_DIR/domaineye-api-darwin-arm64"
build_component "worker" "darwin" "arm64" "$BUILD_DIR/domaineye-worker-darwin-arm64"
build_component "scheduler" "darwin" "arm64" "$BUILD_DIR/domaineye-scheduler-darwin-arm64"

# Windows AMD64
build_component "api" "windows" "amd64" "$BUILD_DIR/domaineye-api-windows-amd64.exe"
build_component "worker" "windows" "amd64" "$BUILD_DIR/domaineye-worker-windows-amd64.exe"
build_component "scheduler" "windows" "amd64" "$BUILD_DIR/domaineye-scheduler-windows-amd64.exe"

echo ""
echo "Build complete!"

# 创建发布包目录结构
echo ""
echo "Creating release packages..."

for platform in linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 windows-amd64; do
    PKG_NAME="domaineye-${VERSION}-${platform}"
    PKG_DIR="$DIST_DIR/$PKG_NAME"

    mkdir -p "$PKG_DIR"

    # 复制二进制文件
    if [ "$platform" = "windows-amd64" ]; then
        cp "$BUILD_DIR/domaineye-api-${platform}.exe" "$PKG_DIR/domaineye-api.exe"
        cp "$BUILD_DIR/domaineye-worker-${platform}.exe" "$PKG_DIR/domaineye-worker.exe"
        cp "$BUILD_DIR/domaineye-scheduler-${platform}.exe" "$PKG_DIR/domaineye-scheduler.exe"
    else
        cp "$BUILD_DIR/domaineye-api-${platform}" "$PKG_DIR/domaineye-api"
        cp "$BUILD_DIR/domaineye-worker-${platform}" "$PKG_DIR/domaineye-worker"
        cp "$BUILD_DIR/domaineye-scheduler-${platform}" "$PKG_DIR/domaineye-scheduler"
        chmod +x "$PKG_DIR"/*
    fi

    # 复制其他必要文件
    cp README.md "$PKG_DIR/" 2>/dev/null || true
    cp LICENSE "$PKG_DIR/" 2>/dev/null || true
    cp docker-compose.yml "$PKG_DIR/" 2>/dev/null || true
    cp -r migrations "$PKG_DIR/" 2>/dev/null || true

    # 创建启动脚本
    if [ "$platform" = "windows-amd64" ]; then
        cat > "$PKG_DIR/start-api.bat" << 'EOF'
@echo off
echo Starting DomainEye API...
domaineye-api.exe
pause
EOF
        cat > "$PKG_DIR/start-worker.bat" << 'EOF'
@echo off
echo Starting DomainEye Worker...
domaineye-worker.exe
pause
EOF
        cat > "$PKG_DIR/start-scheduler.bat" << 'EOF'
@echo off
echo Starting DomainEye Scheduler...
domaineye-scheduler.exe
pause
EOF
    else
        cat > "$PKG_DIR/start-api.sh" << 'EOF'
#!/bin/bash
cd "$(dirname "$0")"
./domaineye-api
EOF
        cat > "$PKG_DIR/start-worker.sh" << 'EOF'
#!/bin/bash
cd "$(dirname "$0")"
./domaineye-worker
EOF
        cat > "$PKG_DIR/start-scheduler.sh" << 'EOF'
#!/bin/bash
cd "$(dirname "$0")"
./domaineye-scheduler
EOF
        chmod +x "$PKG_DIR"/*.sh
    fi

echo "Created package: $PKG_NAME"
done

# 打包 tar.gz
echo ""
echo "Creating tar.gz archives..."

cd "$DIST_DIR"
for dir in domaineye-${VERSION}-*/; do
    if [[ "$dir" != *windows* ]]; then
        tar -czf "${dir%/}.tar.gz" "$dir"
        echo "Created ${dir%/}.tar.gz"
    fi
done
cd ..

# 打包 zip (Windows)
echo ""
echo "Creating zip archives..."

for dir in "$DIST_DIR"/domaineye-${VERSION}-windows-*/; do
    if command -v zip &> /dev/null; then
        (cd "$DIST_DIR" && zip -r "${dir%/}.zip" "$(basename "$dir")")
        echo "Created ${dir%/}.zip"
    else
        echo "zip command not found, skipping zip creation"
    fi
done

# 创建 DEB 包 (仅 Linux AMD64)
echo ""
echo "Creating DEB package..."

if command -v dpkg-deb &> /dev/null; then
    DEB_DIR="$DIST_DIR/deb"
    mkdir -p "$DEB_DIR/usr/bin"
    mkdir -p "$DEB_DIR/usr/share/domaineye/migrations"
    mkdir -p "$DEB_DIR/usr/share/doc/domaineye"
    mkdir -p "$DEB_DIR/etc/domaineye"
    mkdir -p "$DEB_DIR/DEBIAN"

    # 复制文件
    cp "$BUILD_DIR/domaineye-api-linux-amd64" "$DEB_DIR/usr/bin/domaineye-api"
    cp "$BUILD_DIR/domaineye-worker-linux-amd64" "$DEB_DIR/usr/bin/domaineye-worker"
    cp "$BUILD_DIR/domaineye-scheduler-linux-amd64" "$DEB_DIR/usr/bin/domaineye-scheduler"
    cp -r migrations/* "$DEB_DIR/usr/share/domaineye/migrations/" 2>/dev/null || true
    cp README.md "$DEB_DIR/usr/share/doc/domaineye/" 2>/dev/null || true

    # 创建 control 文件
    cat > "$DEB_DIR/DEBIAN/control" << EOF
Package: domaineye
Version: ${VERSION}
Section: net
Priority: optional
Architecture: amd64
Depends: postgresql-client
Maintainer: DomainEye Team <domaineye@example.com>
Description: DNS monitoring and probing system
 DomainEye is a high-performance DNS monitoring
 and probing system based on Go + PostgreSQL + TimescaleDB.
EOF

    # 创建 postinst 脚本
    cat > "$DEB_DIR/DEBIAN/postinst" << 'EOF'
#!/bin/bash
set -e
chmod +x /usr/bin/domaineye-api
chmod +x /usr/bin/domaineye-worker
chmod +x /usr/bin/domaineye-scheduler
echo "DomainEye installed successfully!"
echo "Please configure database connection before starting services."
EOF
    chmod 755 "$DEB_DIR/DEBIAN/postinst"

    # 构建 DEB
    dpkg-deb --build "$DEB_DIR" "$RELEASE_DIR/domaineye_${VERSION}_amd64.deb"
    echo "DEB package created"
else
    echo "dpkg-deb not found, skipping DEB creation"
fi

# 复制 tar.gz 到 release 目录
echo ""
echo "Copying archives to release directory..."
cp "$DIST_DIR"/*.tar.gz "$RELEASE_DIR/" 2>/dev/null || true
cp "$DIST_DIR"/*.zip "$RELEASE_DIR/" 2>/dev/null || true

# 生成校验和
echo ""
echo "Generating checksums..."
cd "$RELEASE_DIR"
if command -v sha256sum &> /dev/null; then
    sha256sum * > SHA256SUMS.txt
elif command -v shasum &> /dev/null; then
    shasum -a 256 * > SHA256SUMS.txt
fi
cd ..

echo ""
echo "=========================================="
echo "Release build complete!"
echo "=========================================="
echo ""
echo "Release files in: $RELEASE_DIR"
ls -lh "$RELEASE_DIR/"
