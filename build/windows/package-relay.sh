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
  --arch amd64 --out rsrc --file-version 0.1.2.0 --product-version 0.1.2.0
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
  -tags "production,relayonly,comlauncher,packedassets,grpcnotrace" \
  -trimpath -ldflags "-s -w -X main.version=v0.1.2-relay -H windowsgui" \
  -o dist/relay/RelayLauncher.exe .
rm -f rsrc_windows_*.syso
# magpie.com runs the program named in its trailer. With none, it looks
# for magpie.exe. Point it at RelayLauncher.exe.
python3 - << 'PY'
from pathlib import Path
launcher = Path("internal/update/launcher-amd64.com").read_bytes()
magic = b"\x00magpie-com-target"
Path("dist/relay/magpie.com").write_bytes(launcher + b"\x00RelayLauncher.exe" + magic)
PY
cat > dist/relay/README.txt << 'EOF'
Relay Launcher
Double-click RelayLauncher.exe, or use the Start menu shortcut from the installer.
In a terminal, magpie.com beside it runs that program. Settings stay in %USERPROFILE%\.config\magpie.
WebView2, which current Windows 11 includes, is required for the window.
This build does not update itself from magpie's feed.
EOF
makensis -DROOT="$(pwd)" build/windows/relay-launcher.nsi
rm -f dist/RelayLauncher-windows-amd64.zip
( cd dist/relay && zip -q ../RelayLauncher-windows-amd64.zip RelayLauncher.exe magpie.com README.txt )
echo "dist/RelayLauncher-Setup.exe"
echo "dist/RelayLauncher-windows-amd64.zip"
