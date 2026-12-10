<p align="center"><img src="docs/hero.png" alt="Relay Launcher. 一键登录，在本地 Agent 里使用 x6.ai. One-click login for your local agents." width="1200"></p>

<p align="right"><a href="README.md">简体中文</a> · <strong>English</strong></p>

<div align="center">

Connect the coding apps already on this computer to one [x6.ai](https://x6.ai) account.

Log in once, then connect each app once. Requests go through the local gateway at `127.0.0.1:3426`.

[![Windows](https://img.shields.io/badge/Windows-Setup.exe-0078D4?logo=windows&logoColor=white)](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-Setup.exe)
[![macOS](https://img.shields.io/badge/macOS-DMG-000000?logo=apple&logoColor=white)](https://github.com/saigonyangan-dev/magpie/releases/download/v0.1.17-relay/RelayLauncher-macos.dmg)
[![v0.1.24d](https://img.shields.io/badge/release-v0.1.24d--relay-111111)](https://github.com/saigonyangan-dev/magpie/releases/latest)

</div>

## Download

The current Latest release is **v0.1.24d-relay**.

| | File | |
| --- | --- | --- |
| Windows | [RelayLauncher-Setup.exe](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-Setup.exe) | The installer. It installs WebView2 when that runtime is missing. The portable zip is [RelayLauncher-windows-amd64.zip](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-windows-amd64.zip). Opening it installs WebView2 when the runtime is missing. |
| macOS | [RelayLauncher-macos.dmg](https://github.com/saigonyangan-dev/magpie/releases/download/v0.1.17-relay/RelayLauncher-macos.dmg) | A universal binary (Apple silicon and Intel). Ad-hoc signature only. **Not** notarized by Apple. The first open may need Control-click → Open. The app zip is [RelayLauncher-macos.zip](https://github.com/saigonyangan-dev/magpie/releases/download/v0.1.17-relay/RelayLauncher-macos.zip). |

In 0.1.24, three cards are added — Qoder CN CLI, Hermes Agent and Pi — and every card says whether it is a CLI or a desktop app. The Qoder CN desktop app alone counts as installed. Grok Build CLI with only a config and no program is no longer shown as connected, and opening a CLI that is missing names the command. The window has a liquid-glass look.

In 0.1.23, four cards are added — Cline, Qoder, Qwen Code and Droid — together with every fix since v0.1.19: the freeze after signing in, signing back in after signing out, ZCode/WorkBuddy not opening, and Claude's 400 when changing reasoning effort.

The Windows packages are on [Latest](https://github.com/saigonyangan-dev/magpie/releases/latest). The macOS files remain on [v0.1.17-relay](https://github.com/saigonyangan-dev/magpie/releases/tag/v0.1.17-relay).

## Main window

The 0.1.17 main window. Installed apps can be connected. An app that is not installed gets its vendor's download page.

| 简体中文 | English |
| --- | --- |
| <img src="docs/relay/main-zh.png" width="420" alt="Relay Launcher 0.1.17 Simplified Chinese main window: Codex and Claude connected"> | <img src="docs/relay/main-en.png" width="420" alt="Relay Launcher 0.1.17 English main window: Codex and Claude connected"> |

## How to

1. Install the Windows or macOS package above and open Relay Launcher.
2. Click **Log in**. The browser opens x6.ai. Relay Launcher keeps the device key; you do not paste it. Before login you can pick a route: China, Global, or Auto.
3. Install the coding app you want. On a row that is not installed, **Download** opens that vendor's own page.
4. Back in Relay Launcher, click **Connect** on an installed app. That writes the app's config at the local gateway, so the app uses the x6.ai account you signed in with.
5. A connected app has **Open**. If the config was changed somewhere else, the button becomes **Connect again**.

Closing the window does not quit. On Windows, close hides to the tray. On macOS, close hides to the menu-bar icon, and minimize goes to the Dock. Quit is on the tray or the menu, not on the window's close button.

## Apps with one-click connect

These 17 cards are the whole main screen, in the program's order. Each one connects in one click, except Cherry Studio: that card opens an import link and does not write the database.

No card is detect-only.

The shared steps are: install the app, open Relay Launcher, sign in to x6, then click Connect.

| App | Where it is found | What Connect does |
| --- | --- | --- |
| Codex (desktop app) | Windows: the Codex app from the Microsoft Store. macOS: `ChatGPT.app` or `Codex.app`, bundle id `com.openai.codex`. The ChatGPT chat app of the same name is not this one. | Writes `~/.codex/config.toml`, the same file the Codex CLI uses. |
| Claude | Windows: Claude from the Microsoft Store / MSIX, not an exe under Programs. macOS: `Claude.app` in `/Applications` or `~/Applications`. | Points Claude Desktop at the local gateway. |
| Claude Code | Windows and macOS: the `claude` command on `PATH`. | Writes `~/.claude/settings.json`. |
| Codex (CLI) | Windows and macOS: the `codex` command on `PATH`. | Writes the same `~/.codex/config.toml`. |
| Antigravity | Windows: the per-user Antigravity install. macOS: `Antigravity.app`. | Points Antigravity's gateway at this computer. |
| WorkBuddy | macOS: `WorkBuddy.app` only (`com.tencent.workbuddy.mac`). A data folder left behind after the app is trashed does not count. Windows: the data folder `~/.workbuddy` (or `WORKBUDDY_CONFIG_DIR`) counts; there is no separate install-path check. | Writes WorkBuddy's model list so requests use the local gateway. |
| DeepSeek Harness | Windows: the per-user DeepSeek Harness install. macOS: `DeepSeek Harness.app`, including one folder down inside Applications. | Writes its routes. The default route is Chat Completions. |
| Gemini CLI | Windows and macOS: Gemini CLI on `PATH`. | Writes `~/.gemini/settings.json`. |
| Kimi Code | Windows and macOS: Kimi Code on `PATH`. | Writes `~/.kimi/config.toml`. |
| OpenCode | Windows and macOS: OpenCode on `PATH`. | Writes OpenCode's `opencode.json` (usually `~/.config/opencode/`). |
| Cherry Studio | This card is always shown. On macOS the app is `Cherry Studio.app`. Connect does not wait until an install is found. | **Does not write the database.** Opens Cherry Studio's own provider link, `cherrystudio://providers/api-keys`. Disconnect does not restore a database. |
| Grok Build | Windows and macOS: `grok` under `~/.grok/bin`, or that command on `PATH`. This is not the Grok chat app. | Writes `~/.grok/config.toml`. |
| ZCode | Windows: `%LOCALAPPDATA%\Programs\ZCode\ZCode.exe`. macOS: `ZCode.app` in `/Applications` or `~/Applications` (the executable is `Contents/MacOS/ZCode`). After it has written config, `~/.zcode` also counts as installed. | Writes both `~/.zcode/v2/config.json` and `provider_config.json`. |
| Cline | Windows and macOS: the `cline` command on `PATH`, data folder `~/.cline`. | Writes `~/.cline/data/settings/providers.json` and a `models.json` beside it. |
| Qoder | Windows and macOS: the Qoder command on `PATH`, or `~/.qoder` (the CN build uses `~/.qoder-cn`). | Writes `~/.qoder/settings.json`. |
| Qwen Code | Windows and macOS: the `qwen` command on `PATH` (a Gemini CLI fork). | Writes `~/.qwen/settings.json`. |
| Droid | Windows and macOS: the `droid` command on `PATH` (Factory CLI). | Writes `~/.factory/settings.json`. |

The two Codex cards do not both appear for no reason. Only the desktop app is shown when only that is installed, only the CLI when only that is installed, both when both are installed, and only the desktop card (as not installed) when neither is.

Opened from the Finder or the Dock, the Mac app also reads the login shell's `PATH`, so a CLI installed with Homebrew or npm can still be found.

## Language

When the system language is any `zh-*`, the window is Chinese: `zh-TW`, `zh-HK`, and `zh-Hant` are Traditional, and other Chinese tags are Simplified. Every other system language is English.

Settings can override that. In 0.1.17 the four choices are **Follow Windows**, **简体中文**, **繁體中文**, and **English**. On macOS the first label still says Follow Windows; it still reads the system language. A saved Simplified, Traditional, or English choice wins.

## Where files live

| | Windows | macOS |
| --- | --- | --- |
| Settings | `%USERPROFILE%\.config\relay-launcher` | `~/.config/relay-launcher` |
| Log | `%LOCALAPPDATA%\relay-launcher\logs` | `~/Library/Logs/relay-launcher` |
| Gateway | `127.0.0.1:3426` | `127.0.0.1:3426` |

Rules are signed. A file that verifies takes effect at once, with no reinstall.

---

Built on magpie (MIT), © yetone.

Capability rules include ZCode (Apache-2.0), © Z.ai.
