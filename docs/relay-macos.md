# Relay Launcher on macOS

The Mac app is built on a GitHub-hosted Mac (`macos-latest`) by
[`.github/workflows/relay-macos.yml`](../.github/workflows/relay-macos.yml),
which runs `sh build/darwin/package-relay.sh`. That script links WebKit.
It refuses to run on Linux. The upstream file `.github/workflows/release.yml`
is not this pipeline and is not run for this package.

The package already published is on `v0.1.17-relay` and stays there.
A build from this tree stamps `v0.1.18-relay` (`CFBundleShortVersionString`
`0.1.18`). It is not uploaded until that release exists, and it is not
attached to `v0.1.17-relay`.

## What the package is

- `Relay Launcher.app`, displayed as Relay Launcher, bundle id
  `x6.relay-launcher`, executable `RelayLauncher`.
- A disk image `RelayLauncher-macos.dmg` and a zip of the app,
  `RelayLauncher-macos.zip`.
- Apple Silicon, and Intel as well when the amd64 build links. The
  checksum file records which.
- Ad-hoc signed (`codesign --sign -`) so Apple Silicon can run the
  binary. Not Developer ID signed. Not notarized. Gatekeeper warns.
  The first open is Control-click, then Open.
- The icon is the yellow X6 tile. The upstream `Assets.car` (the bird)
  is not in the bundle, so the Dock draws this tile.

This package was not installed on a Mac and the window was not exercised
on a Mac when it was packed. Those checks are for a Mac.

## Where it keeps files

| What | Where |
| --- | --- |
| Settings, providers, usage | `~/.config/relay-launcher` |
| Log | `~/Library/Logs/relay-launcher` |
| Cache that can be fetched again | `~/.cache/relay-launcher` |
| Gateway | `127.0.0.1:3426` |

A folder named `data`, or a file named `.portable`, beside the `.app`
makes it portable, the same rule as the Windows build.

## Window

Close (the red button) hides the window. The menu bar icon stays, and a
click on it brings the window back. Quit is the menu, not Close.
Minimize (the yellow button) puts the window in the Dock while the
window is open. The header is the drag region. The traffic lights sit
in the left of that header.

The menu bar icon is the yellow tile, not a template. A template would
turn the opaque square into a solid block.

The language follows the Mac's preferred language: any `zh-*` is
Chinese (Simplified, or Traditional for `zh-TW`, `zh-HK` and
`zh-Hant`), and every other language is English. Settings can override
that: Follow system / 简体中文 / 繁體中文 / English.

## Coding apps

The cards use the same Mac locations the app already knows. A desktop
app is the bundle in `/Applications`, `~/Applications`, or one folder
down inside those, matched by bundle id. A CLI is the program on the
PATH a login shell has, including Homebrew, because an app opened from
Finder does not start with that PATH.

| Card | How a Mac install is recognised |
| --- | --- |
| Codex app | `ChatGPT.app` or `Codex.app`, bundle id `com.openai.codex` |
| Claude | `Claude.app`, bundle id `com.anthropic.claudefordesktop` |
| Claude Code, Codex CLI, Gemini CLI, Kimi Code, OpenCode, Grok Build | the CLI on the login PATH, or `~/.grok/bin/grok` for Grok Build |
| Antigravity | `Antigravity.app`, `com.google.antigravity` |
| WorkBuddy | `WorkBuddy.app`, `com.tencent.workbuddy.mac`. The data folder alone does not count on a Mac |
| DeepSeek Harness | `DeepSeek Harness.app`, `com.deepseek.dsh` |
| Cherry Studio | the providers link; the database is only read |
| ZCode | `ZCode.app` (`Contents/MacOS/ZCode`) in `/Applications` or `~/Applications`, or `~/.zcode` once the app has written it |

Windows Store paths (`%LOCALAPPDATA%`, AppX) are not how these apps are
found on a Mac. The Windows installer path for ZCode
(`%LOCALAPPDATA%\Programs\ZCode\ZCode.exe`) is still the Windows check.

Signed rules are the copy embedded in the binary, then a newer signed
copy from the GitHub file this branch publishes, then `x6.ai` when that
address is still configured. The unsigned rules repository is not used.
