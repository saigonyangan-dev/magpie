# Relay Launcher

Branded fork of [yetone/magpie](https://github.com/yetone/magpie) (MIT). The customer app talks only to the X6 relay at `https://api.x6.ai/v1`.

A `relayonly` build keeps its own files in `~/.config/relay-launcher` (and the cache, state and log folders of that name). It does not read or import `~/.config/magpie`. Its gateway listens on `127.0.0.1:3426` unless `RELAY_LAUNCHER_ADDR` is set; `MAGPIE_ADDR` is ignored. The provider id it writes into agents is `relay-launcher`, and model rows say `via Relay Launcher`, so connecting or disconnecting it does not treat an upstream magpie's wiring as its own. `LICENSE` and the upstream copyright stay. The only place the word magpie is meant to be read is Settings › About: `Built on magpie (MIT), © yetone.`

## Customer binary

From the repository root, with Go installed:

```bash
# Linux
go build -tags 'nogui relayonly grpcnotrace' -trimpath \
  -ldflags '-s -w -X main.version=relay-dev' -o relay-launcher .

# Windows
GOOS=windows GOARCH=amd64 go build -tags 'nogui relayonly grpcnotrace' -trimpath \
  -ldflags '-s -w -X main.version=relay-dev' -o relay-launcher.exe .
```

`make cli` and `make build` pass `relayonly` as well. `make test` does not.

A desktop build with the window (`make build`, without `nogui`) still needs the platform webview libraries. The commands above are the terminal build the previous package produced.

## Relay-only switch

`x6-relay` is the first preset in `internal/provider/presets.go`:

| API | Preset value | Request the gateway sends |
| --- | --- | --- |
| Chat | `https://api.x6.ai/v1` | `POST https://api.x6.ai/v1/chat/completions` |
| Responses | `https://api.x6.ai/v1` | `POST https://api.x6.ai/v1/responses` |
| Anthropic | `https://api.x6.ai` | `POST https://api.x6.ai/v1/messages` |
| Model list | (from the chat base) | `GET https://api.x6.ai/v1/models` |

Anthropic's base is the host on purpose. `Provider.Base(Anthropic)` keeps a host that does not already end in `/v1` or `/v1/messages` (`anthropicBase` in `internal/provider/provider.go`), and the gateway joins `/v1/messages` (`pathOf` in `internal/gateway/gateway.go`). A base of `https://api.x6.ai/v1` would be cut back to the host and then asked at the same `/v1/messages`. The relay must accept that Messages URL, plus the chat, responses, and `/v1/models` URLs. Messages requests also send `anthropic-version: 2023-06-01`.

Which presets the add sheet lists is compile-time:

- `-tags relayonly` (`internal/provider/relay_preset_only.go`) lists only `x6-relay`. A shipped binary cannot be switched back.
- Any build without that tag, including `go test`, lists `x6-relay` and every upstream preset.

There is no `RELAY_PRESET_ONLY` environment variable.

The provider editor for `x6-relay` shows the API key and **Save and load models** (or **Save** once the provider exists). Pasting a new key into that field and saving replaces the stored key; an empty field leaves the saved key. That editor code lives in `internal/gui/assets/plugins/relay/relay.js`, loaded before `app.js`, so the core script budget only pays for the hooks in `drawEditor`. Pages other than Agents and Providers are hidden by `relay.hides`, applied in `navHides`. The nav buttons in `index.html` are not marked `hidden`; `navHides` assigns that itself.

The preset icon is `internal/gui/assets/icons/x6.png`, the official X6 mark. The window, tray, favicon, installer and Windows version resource use that same picture. `build/check-relay-visible.mjs` fails when installer text, locale prose, or a built binary still shows magpie outside that About credit. CI runs it on Linux.

`internal/gui/core_budget_test.go` is raised by the bytes those hooks add (67 on this tree). The reason is in the commit that raised it, not in the test's comment.

## What a real key showed

Checked through the GUI save handler and the local gateway, not by calling the relay on its own. Model used for most protocol calls: `anthropic/claude-haiku-5-5-discount`. A native chat check used `deepseek/deepseek-flash-discount`.

| Check | Result |
| --- | --- |
| Save and load models | 43 models in about 2s |
| Chat, not streaming | ok (Haiku about 43s; DeepSeek Flash about 2s) |
| Chat, streaming | ok |
| Responses, not streaming | ok |
| Responses, streaming | ok, including `: keepalive` comments |
| Messages, not streaming | ok (about 13s on a retry; a 50s client limit was too short the first time) |
| Messages, streaming | ok |
| Chat tool call | ok (`echo` with `{"text":"ok"}`) |
| Messages tool call | ok (`tool_use`) |
| `developer` role and `max_completion_tokens` on Haiku | both accepted |
| Unknown model id | gateway returns the relay's 404 and names the model |
| Codex `exec` one prompt | ok. The relay has no WebSocket (`404`); magpie already sends the turn over HTTP |
| Claude Code one prompt | ok on a Claude id such as `x6-relay/anthropic/claude-haiku-5-5-discount`. Claude Code 2.1.335 rejects `x6-relay/openai/gpt-6.2-sol-discount` as `unrecognized_model` and does not call the gateway. Connecting Claude Code, when it would otherwise land on that first listed model, picks the first `x6-relay` model whose id starts with `claude-` |
| Disconnect | Codex's model goes back to what it was and `model_provider` is cleared. The provider table this build wrote (`[model_providers.relay-launcher]`) stays once it has been written, the same way upstream leaves its own table. Claude's model goes back. An `env` object that was not in the file before this build connected, and is empty once its keys are gone, is removed |

`claude1M` does not put `[1m]` on an `x6-relay/` id. Claude Code 2.1.335 treats that suffix as an unknown model and never sends the turn.

A short cap on `openai/gpt-6.2-sol-discount` returned `ok` with `finish_reason=stop`, not an empty body. Models that are listed but not callable are not filtered in advance; a call that names one the relay does not serve comes back as that 404.

## Windows package

`sh build/windows/package-relay.sh` cross-compiles the windowed app (`production,relayonly,comlauncher,packedassets,grpcnotrace`, `-H windowsgui`). WebView2 needs no cgo, so the build does not need Windows. It writes:

- `dist/RelayLauncher-Setup.exe`, the published NSIS installer. It downloads the Evergreen WebView2 bootstrapper when that runtime is missing. It installs for the current user under `%LOCALAPPDATA%\Relay Launcher`, adds a Start menu shortcut named Relay Launcher, a desktop shortcut of the same name (checked by default, and created by a silent install) that uses the X6 icon in `RelayLauncher.exe`, and an uninstaller that removes both shortcuts. Installed apps shows DisplayName Relay Launcher, Publisher x6.ai, and this exe as DisplayIcon. The program file is `RelayLauncher.exe`. `RelayLauncher.com` beside it runs that program from a terminal.
- `dist/RelayLauncher-windows-amd64.zip`, the same two programs, the signed rules, and a short README.

`RELAY_OFFLINE=1` also writes `dist/RelayLauncher-Setup-Offline.exe`, which embeds the standalone WebView2 runtime. That file is not published.

A relay-only build does not check or download an update feed. About shows the version and no update offer.

Version resources say ProductName Relay Launcher, CompanyName x6.ai, OriginalFilename RelayLauncher.exe. The manifest identity is `x6.ai.RelayLauncher`. The binaries are not signed. Windows SmartScreen will warn.

The window itself needs WebView2, which Wine does not have, so the desktop UI was checked in a browser against the same assets.

## What the window says

A `relayonly` build shows Relay Launcher on the window, the tray tooltip and menu, the header, and the page. The config folder it shows is `~/.config/relay-launcher`. Settings › About starts with Relay Launcher and the line `Built on magpie (MIT), © yetone.` Links to usemagpie.ai, the upstream GitHub repository and Discord are not shown. The header logo is the X6 mark, not the magpie bird.

## Sign-in

With no X6 provider saved, the window opens on Providers and shows **Log in with X6**. After that login, or after **Use an API key instead** is saved, it opens Agents. An install that already has the provider opens on Agents. The Agents quick start is those two steps: log in with X6, then connect an agent. The routing step, the plugins row, and the profiles bar are not shown.

The first screen is **Log in with X6**. Relay Launcher opens the system browser on the harness authorize URL for the selected line, listens on `127.0.0.1` (never `localhost`) for `/x6/oauth/callback`, checks `state`, and exchanges the code at the same harness host. The device id is a UUID created once per install. The API key from `POST /harness/v1/devices/credential` is stored in `x6-session.json` (mode 0600) in the relay config directory, not in an agent config. Access tokens stay in memory. Refresh, wallet (at least every 60s, backing off on 429), and logout (`POST /harness/v1/auth/logout`, then the local secret is deleted) all use the line that issued the session.

| Line | Harness | Console | Data plane |
| --- | --- | --- | --- |
| `cn` (default, pinned) | `https://harness-api.x6.ai` | `https://console.x6.ai` | `https://api.x6.ai` |
| `global` | `https://harness-api.x6pro.io` | `https://console.x6pro.io` | `https://api.x6pro.io` |

OpenAI-compatible calls use `{data}/v1`. Anthropic uses `{data}` with no extra `/v1`. **Use an API key instead** is still on the first screen for a key the customer already has. The balance row shows USD `available_balance` and `points_remaining` when the wallet returns them.

## Signed rules

The launcher applies a signed rules file: model capabilities, one record per agent, and pair overrides. `caps.Refresh` tries hosts in this order, and uses a file only after the ed25519 signature matches `internal/caps/rulespub.key`:

1. GitHub, the primary URL in `internal/caps/endpoints.json`. Until this branch is merged, that is the raw file on `cursor/relay-launcher-82fa`. After merge, point it at `main` or a stable `latest`.
2. `https://x6.ai/relay/rules.json`, only while that mirror is still set.
3. The last file that verified, `relay-rules.json` and `relay-rules.json.sig` in the settings directory.
4. The copy embedded in the binary, also installed beside the program as `relay-rules.json`.

A bad signature or a schema other than 1 leaves the previous document in place. Pack and sign with the private key kept outside the repository:

```bash
go run ./cmd/relay-rules pack -key <private-key-file> -revision <label>
```

That rewrites `rules/relay-rules.json` and `internal/caps/bundled/relay-rules.json`, and the `.sig` beside each. Commit those four files. The same command is how a server admin publishes a new revision: sign, commit, push the branch the primary URL names. `go run -tags relayonly ./cmd/relay-matrix -key <api-key-file>` sends every model through every agent writer on the local gateway.

A model skipped for every agent (`"agent": "*"`) is left out of the model list.

## Not done yet

- A human X6 account is required to finish the browser approval. Everything up to the authorize redirect, and everything after the loopback callback, is covered by a mock harness.
