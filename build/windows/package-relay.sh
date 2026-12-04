#!/bin/sh
# Windows customer build of Relay Launcher: GUI exe (WebView2, no cgo, so
# it cross-compiles), an NSIS installer, and a portable zip.
# Run from anywhere:  sh build/windows/package-relay.sh
set -eu
cd "$(dirname "$0")/../.."

mkdir -p dist/relay
go run ./build/assetpack internal/gui/assets internal/gui/assets.zip
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false \
  -tags relayonly -ldflags="-s -w" -o internal/update/launcher-amd64.com ./internal/update/launcher
go run github.com/tc-hib/go-winres@v0.3.3 make --in build/windows/winres-relay.json \
  --arch amd64 --out rsrc --file-version 0.1.11.0 --product-version 0.1.11.0
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
  -tags "production,relayonly,comlauncher,packedassets,grpcnotrace" \
  -trimpath -ldflags "-s -w -X main.version=v0.1.11-relay -H windowsgui" \
  -o dist/relay/RelayLauncher.exe .
rm -f rsrc_windows_*.syso
# RelayLauncher.com runs the program named in its trailer. Named this way,
# a terminal's RelayLauncher resolves to the console helper, which starts
# RelayLauncher.exe.
python3 - << 'PY'
from pathlib import Path
launcher = Path("internal/update/launcher-amd64.com").read_bytes()
magic = b"\x00relay-launcher-com-target"
Path("dist/relay/RelayLauncher.com").write_bytes(launcher + b"\x00RelayLauncher.exe" + magic)
PY
cat > dist/relay/README.txt << 'EOF'
Relay Launcher
Double-click RelayLauncher.exe, or use the Start menu shortcut from the installer.
In a terminal, RelayLauncher.com beside it runs that program. Settings stay in %USERPROFILE%\.config\relay-launcher.
WebView2, which current Windows 11 includes, is required for the window.
This build does not replace itself from an update feed.
Built on magpie (MIT), © yetone.
EOF
node build/check-relay-visible.mjs dist/relay/RelayLauncher.exe
makensis -DROOT="$(pwd)" build/windows/relay-launcher.nsi
rm -f dist/RelayLauncher-windows-amd64.zip
( cd dist/relay && zip -q ../RelayLauncher-windows-amd64.zip RelayLauncher.exe RelayLauncher.com README.txt )
echo "dist/RelayLauncher-Setup.exe"
echo "dist/RelayLauncher-windows-amd64.zip"
