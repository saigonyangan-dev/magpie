#!/bin/sh
# Windows customer build of Relay Launcher: GUI exe (WebView2, no cgo, so
# it cross-compiles), an NSIS installer, and a portable zip.
# Run from anywhere:  sh build/windows/package-relay.sh
set -eu
cd "$(dirname "$0")/../.."

mkdir -p dist/relay
go run ./build/assetpack internal/gui/assets internal/gui/assets.zip
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false \
  -ldflags="-s -w" -o internal/update/launcher-amd64.com ./internal/update/launcher
go run github.com/tc-hib/go-winres@v0.3.3 make --in build/windows/winres-relay.json \
  --arch amd64 --out rsrc --file-version 0.1.1.0 --product-version 0.1.1.0
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
  -tags "production,relayonly,comlauncher,packedassets,grpcnotrace" \
  -trimpath -ldflags "-s -w -X main.version=v0.1.1-relay -H windowsgui" \
  -o dist/relay/magpie.exe .
rm -f rsrc_windows_*.syso
cp internal/update/launcher-amd64.com dist/relay/magpie.com
cat > dist/relay/README.txt << 'EOF'
Relay Launcher
Double-click magpie.exe, or use the Start menu shortcut from the installer.
The program file keeps the name magpie.exe. Settings stay in %USERPROFILE%\.config\magpie.
WebView2, which current Windows 11 includes, is required for the window.
EOF
makensis -DROOT="$(pwd)" build/windows/relay-launcher.nsi
rm -f dist/RelayLauncher-windows-amd64.zip
( cd dist/relay && zip -q ../RelayLauncher-windows-amd64.zip magpie.exe magpie.com README.txt )
echo "dist/RelayLauncher-Setup.exe"
echo "dist/RelayLauncher-windows-amd64.zip"
