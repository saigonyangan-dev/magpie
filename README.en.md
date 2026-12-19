<p align="center"><img src="docs/hero.png" alt="Relay Launcher. 一键登录，在本地 Agent 里使用 x6.ai. One-click login for your local agents." width="1200"></p>

<p align="right"><a href="README.md">简体中文</a> · <strong>English</strong></p>

<div align="center">

Connect the coding apps already installed on this computer to one [x6.ai](https://x6.ai) account.

Sign in once, then click Connect on each app. Requests go through the local gateway at `127.0.0.1:3426`.

[![Windows](https://img.shields.io/badge/Windows-installer-0078D4?logo=windows&logoColor=white)](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-Setup.exe)
[![macOS](https://img.shields.io/badge/macOS-disk_image-000000?logo=apple&logoColor=white)](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-macos.dmg)
[![v0.1.30](https://img.shields.io/badge/release-v0.1.30--relay-111111)](https://github.com/saigonyangan-dev/magpie/releases/latest)

</div>

## Download

The current Latest release is **v0.1.30-relay**.

| | File | |
| --- | --- | --- |
| Windows | [RelayLauncher-Setup.exe](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-Setup.exe) | The installer, recommended. It installs WebView2 when that runtime is missing. The portable build is [RelayLauncher-windows-amd64.zip](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-windows-amd64.zip). |
| macOS | [RelayLauncher-macos.dmg](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-macos.dmg) | Universal (Apple silicon and Intel). Ad-hoc signature only, **not** notarized by Apple. The first time, Control-click Relay Launcher in Applications and choose Open. The app zip is [RelayLauncher-macos.zip](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-macos.zip). |

Both systems' files are on [Latest](https://github.com/saigonyangan-dev/magpie/releases/latest); the release page lists every file's SHA-256.

### Automatic updates

From v0.1.24d, Relay Launcher checks for a new version itself: on start, then every 6 hours. When one is out, the home screen shows **Update and restart**, and a system notification appears while the window is in the tray or menu bar. One click downloads, verifies and installs it in place, then restarts in a few seconds. No more downloading the installer by hand. Settings → Updates has **Check now**.

The update manifest is signed with a dedicated release key, and each file's SHA-256 is checked before installing; anything that does not match is not installed. 0.1.23 and earlier have no updater, so install v0.1.24d by hand once. On macOS, keep the app in Applications so it can replace itself.

### Recent changes

- **0.1.30**: connected apps keep an up-to-date model list: while signed in, the X6 model list is fetched at start and every 30 minutes, and new models are written into connected apps (WorkBuddy and others; quit the app fully and reopen it), also after Refresh; fixes signing in again after signing out when no browser appeared and the button stayed grey: Windows opens the sign-in page a more reliable way, and while waiting shows "Browser didn't open? Reopen · Copy link · Cancel"; clicking Sign in again while waiting reopens the same page.
- **0.1.29**: Gemini CLI 0.73 run from a new (untrusted) project no longer ignores the key the launcher wrote and asks for GEMINI_API_KEY: connecting turns Gemini's folder trust off, and disconnecting or switching back restores your own setting; models with no default reasoning level (Kimi Code, Droid, WorkBuddy and others) now default to high instead of the top level, max (faster, cheaper); the log now shows the rules URL actually fetched (it showed a non-existent RelayLauncher repository); OpenCode's desktop app is detected (the app alone counts as installed, the card says CLI / Desktop / CLI + Desktop, Open prefers the desktop app when one is installed, and Connect restarts the app and its background service too); the desktop apps of Kimi Code, Hermes Agent and Droid (Factory) are detected (Open starts the app when there is no CLI); more install locations are found (the Kimi, Grok, Codex, Qwen and Pi installer folders, Grok Build from npm, Volta, asdf, mise, pnpm, yarn, MacPorts, Nix, Scoop, WinGet and others); GPT-6.3 Astra supports the Persistent level (Persistent is added at the end of the level list and is sent to the relay as Responses reasoning.effort "disabled"; it is never the default); bundled rules 2026-12-15.1.
- **0.1.28**: fixes the 400 (`content` is null) a Responses request got when the history had a blank assistant message; a failed rules fetch is retried after 1, 2, 5 and 10 minutes instead of an hour, from a new jsDelivr mirror reachable in mainland China too (still signature-checked), and an older mirror copy or cache never replaces newer rules; each fetch is written to app.log; WorkBuddy now defaults to a 200K context (1M is still in its menu), so long chats compact; bundled rules 2026-12-13.1 (gpt-6.3-astra prefers Chat).
- **0.1.27**: while the model list loads after sign-in, Connect turns grey and reads "Loading models…" instead of looking like a yellow button that does nothing; when the model list fails to load, the home screen says so and what to do (sign in again, or check this computer can reach X6).
- **0.1.26**: fixes the "kv is not defined" error 0.1.25 showed on the Settings page; apps installed to a folder of your own are now found through the install location Windows registered (WorkBuddy / WorkBuddy AI, ZCode, Cherry Studio, Claude, Antigravity, dsh, Grok, Pi/OpenCode); at start-up the launcher only reopens desktop apps: CLI sessions running since before the quit are left alone, and only CLIs started while the launcher was closed are restarted (in their own working folder where possible); Codex Fast mode stays on across a quit and restart; the main screen adds a one-line hint to fully quit and reopen an agent app if models don't respond after connecting.
- **0.1.25**: after Connect or Reconnect, any running copy of that app (desktop and CLI) is force-quit right away; the desktop app opens again and a CLI gets a new terminal, so the new settings take effect without quitting by hand. Quitting the launcher now puts connected apps back to their own settings by default, and the next start connects them again (Settings › On quit to turn off).
- **0.1.24d**: built-in automatic updates; new Qoder CN CLI, Hermes Agent and Pi cards; every card says CLI or Desktop app, and apps whose CLI and desktop app share one config are marked "CLI · Desktop app"; Codex is one card; new liquid-glass look.
- **0.1.23**: new Cline, Qoder, Qwen Code and Droid cards, plus fixes for the freeze after signing in, signing back in after signing out, ZCode/WorkBuddy not opening, and Claude's 400 when changing reasoning effort.

## Main window

The v0.1.24d main window. Connected apps open directly; installed ones connect with one click; missing ones link to their vendor's download page.

| 简体中文 | English |
| --- | --- |
| <img src="docs/relay/main-zh.png" width="420" alt="Relay Launcher 0.1.24d Simplified Chinese main window"> | <img src="docs/relay/main-en.png" width="420" alt="Relay Launcher 0.1.24d English main window"> |

## How to

1. Install the Windows or macOS package above and open Relay Launcher.
2. Click **Sign in**. Your browser opens x6.ai; after you sign in, the key stays on this computer, with nothing to paste. Before signing in you can pick a line: China, Global or Auto.
3. Install the coding apps you want first. Under Not installed, **Download** opens the vendor's own page.
4. Back in Relay Launcher, click **Connect** on an app under Installed, not connected. It points that app's config at the local gateway, and from then on the app uses the x6.ai account you signed in with.
5. If the app is running when you connect it, the launcher ends it and opens it again (a CLI gets a new terminal); a session in progress is interrupted. Click **Open** on a connected app. If its config was changed elsewhere, the button becomes **Reconnect**.

Closing the window does not quit. On Windows it goes to the tray; on macOS to the menu bar icon, and minimize goes to the Dock. Quit is in the tray or menu.

## Apps you can connect

The main window groups apps as Connected / Installed, not connected / Not installed. Every card says **CLI** or **Desktop app**; apps whose CLI and desktop app share one config are marked **CLI · Desktop app**, count as installed when either is present, and one Connect covers both.

Every card connects in one click except Cherry Studio, which opens its own import link and does not write its database.

| App | Type | Where it is found | What Connect does |
| --- | --- | --- | --- |
| Codex | CLI · Desktop app | Desktop: Codex from the Microsoft Store on Windows; `ChatGPT.app` or `Codex.app` (`com.openai.codex`) on macOS. CLI: `codex` on `PATH`. | Writes `~/.codex/config.toml`, shared by both. One card when the desktop app is installed. |
| Claude | Desktop app | Windows: Claude from the Microsoft Store / MSIX. macOS: `Claude.app`. | Points Claude Desktop at the local gateway. |
| Claude Code | CLI | `claude` on `PATH`. | Writes `~/.claude/settings.json`. |
| Hermes Agent | CLI · Desktop app | `hermes` on `PATH`. | Writes Hermes's config, shared by the CLI and desktop app. |
| Pi | CLI | `pi` on `PATH`. | Writes Pi's model config. |
| Antigravity | Desktop app | Windows: the per-user install. macOS: `Antigravity.app`. | Points its gateway address at this computer. |
| WorkBuddy | Desktop app | macOS: `WorkBuddy.app` (`com.tencent.workbuddy.mac`). Windows: the data folder `~/.workbuddy` (or `WORKBUDDY_CONFIG_DIR`). | Writes its model list; requests go through the local gateway. |
| DeepSeek Harness | CLI · Desktop app | Windows: the per-user install. macOS: `DeepSeek Harness.app`. | Writes its routes, Chat Completions by default. |
| Gemini CLI | CLI | Gemini CLI on `PATH`. | Writes `~/.gemini/settings.json`. |
| Kimi Code | CLI · Desktop app | Kimi Code on `PATH`. | Writes `~/.kimi/config.toml`. |
| OpenCode | CLI · Desktop app | OpenCode on `PATH`. | Writes `opencode.json` (usually `~/.config/opencode/`). |
| Cherry Studio | Desktop app | Always shown. On macOS, `Cherry Studio.app`. | **Does not write its database.** Opens `cherrystudio://providers/api-keys`. |
| Grok Build CLI | CLI | `grok` in `~/.grok/bin` or on `PATH`. Not the Grok chat app. A config with no program does not count as connected. | Writes `~/.grok/config.toml`. |
| ZCode | Desktop app | Windows: `%LOCALAPPDATA%\Programs\ZCode\ZCode.exe`. macOS: `ZCode.app`. | Writes `~/.zcode/v2/config.json` and `provider_config.json`. |
| Cline | CLI | `cline` on `PATH`, data folder `~/.cline`. | Writes `~/.cline/data/settings/providers.json` and `models.json`. |
| Qoder CLI | CLI | The Qoder command on `PATH`, or `~/.qoder`. | Writes `~/.qoder/settings.json`. |
| Qoder CN CLI | CLI | The `qoderclicn` command. A `~/.qoder-cn` folder alone does not count as installed. | Writes `~/.qoder-cn/settings.json`. |
| Qwen Code | CLI | `qwen` on `PATH`. | Writes `~/.qwen/settings.json`. |
| Droid | CLI · Desktop app | `droid` on `PATH` (Factory). | Writes `~/.factory/settings.json`. |

Opened from the Finder or the Dock, the Mac app also reads the login shell's `PATH`, so a CLI installed with Homebrew or npm is still found.

## Language

When the system language is any `zh-*`, the window is Chinese: `zh-TW`, `zh-HK` and `zh-Hant` are Traditional, other Chinese tags Simplified. Every other system language is English. Settings → Language can set **Follow system**, **简体中文**, **繁體中文** or **English**.

## Where files live

| | Windows | macOS |
| --- | --- | --- |
| Settings | `%USERPROFILE%\.config\relay-launcher` | `~/.config/relay-launcher` |
| Log | `%LOCALAPPDATA%\relay-launcher\logs` | `~/Library/Logs/relay-launcher` |
| Gateway | `127.0.0.1:3426` | `127.0.0.1:3426` |

Capability rules are signed. A file that verifies takes effect at once, with no reinstall; new versions of the program itself arrive through the automatic updates above.

---

Built on magpie (MIT), © yetone.

Capability rules include ZCode (Apache-2.0), © Z.ai.
