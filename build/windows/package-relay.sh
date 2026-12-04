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
  --arch amd64 --out rsrc --file-version 0.1.14.0 --product-version 0.1.14.0
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
  -tags "production,relayonly,comlauncher,packedassets,grpcnotrace" \
  -trimpath -ldflags "-s -w -X main.version=v0.1.14-relay -H windowsgui" \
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
The installer installs Microsoft Edge WebView2 if it is not already installed.
The portable zip does not. The window needs that runtime.
This build does not replace itself from an update feed.
relay-rules.json is the signed rules copy shipped with this installer. The launcher uses a newer signed copy from GitHub when that file verifies, then from x6.ai when that address is still configured.
Built on magpie (MIT), © yetone.
EOF
cp rules/relay-rules.json rules/relay-rules.json.sig dist/relay/
node build/check-relay-visible.mjs dist/relay/RelayLauncher.exe
# Official Evergreen Standalone x64 installer (offline). About 280 MB.
# The bootstrapper is ~2 MB but downloads the runtime from Microsoft, which
# fails offline and often in mainland China. The setup embeds this file.
WV2=dist/relay/MicrosoftEdgeWebView2RuntimeInstallerX64.exe
if [ ! -s "$WV2" ]; then
  curl -fsSL -o "$WV2" -L "https://go.microsoft.com/fwlink/p/?LinkId=2124701"
fi
python3 - << 'PY'
from pathlib import Path
p = Path("dist/relay/MicrosoftEdgeWebView2RuntimeInstallerX64.exe")
size = p.stat().st_size
if p.read_bytes()[:2] != b"MZ" or size < 50_000_000:
    raise SystemExit(f"WebView2 offline installer is not usable ({size} bytes)")
print(f"WebView2 offline installer bytes {size}")
PY
makensis -DROOT="$(pwd)" build/windows/relay-launcher.nsi
makensis -DROOT="$(pwd)" -DOFFLINE build/windows/relay-launcher.nsi
python3 - << 'PY'
import struct, zlib
from pathlib import Path
setup_path = Path("dist/RelayLauncher-Setup-Offline.exe")
slim_path = Path("dist/RelayLauncher-Setup.exe")
wv = Path("dist/relay/MicrosoftEdgeWebView2RuntimeInstallerX64.exe")
setup = setup_path.read_bytes()
sig = struct.pack("<I", 0xDEADBEEF) + b"NullsoftInst"
at = setup.find(sig)
if at < 0 or at + 28 > len(setup):
    raise SystemExit("setup has no NSIS header")
# length_of_header sits 24 bytes after DEADBEEF; the high bit means compressed.
hdr_len = struct.unpack_from("<I", setup, at + 24)[0]
compressed = hdr_len & 0x80000000
hdr_len &= 0x7FFFFFFF
blob = setup[at + 28:at + 28 + hdr_len]
header = zlib.decompress(blob, -15) if compressed else blob
text = header.decode("utf-16le", "replace")
need = [
    r"SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}",
    r"Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}",
    "Installing WebView2 runtime…",
    "MicrosoftEdgeWebView2RuntimeInstallerX64.exe",
    "/silent /install",
    "0.0.0.0",
]
for s in need:
    if s not in text:
        raise SystemExit(f"NSIS header missing {s}")
if setup_path.stat().st_size < wv.stat().st_size + 20_000_000:
    raise SystemExit("setup is not large enough to contain the offline installer")
print("offline setup bytes", setup_path.stat().st_size)
print("webview installer bytes", wv.stat().st_size)
print("NSIS header contains the WebView2 installer name, registry keys, and /silent /install")
slim = slim_path.read_bytes()
if slim_path.stat().st_size > 80_000_000:
    raise SystemExit("slim setup is too large to be without the offline runtime")
sig = struct.pack("<I", 0xDEADBEEF) + b"NullsoftInst"
at = slim.find(sig)
hdr_len = struct.unpack_from("<I", slim, at + 24)[0] & 0x7FFFFFFF
blob = slim[at + 28:at + 28 + hdr_len]
header = zlib.decompress(blob, -15)
text = header.decode("utf-16le", "replace")
if "https://go.microsoft.com/fwlink/p/?LinkId=2124703" not in text:
    raise SystemExit("slim setup does not download the Evergreen bootstrapper")
if "MicrosoftEdgeWebView2RuntimeInstallerX64.exe" in text:
    raise SystemExit("slim setup still embeds the offline installer")
print("slim setup bytes", slim_path.stat().st_size)
PY
rm -f dist/RelayLauncher-windows-amd64.zip
( cd dist/relay && zip -q ../RelayLauncher-windows-amd64.zip RelayLauncher.exe RelayLauncher.com README.txt relay-rules.json relay-rules.json.sig )
echo "dist/RelayLauncher-Setup.exe"
echo "dist/RelayLauncher-Setup-Offline.exe"
echo "dist/RelayLauncher-windows-amd64.zip"
