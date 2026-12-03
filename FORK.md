# Relay Launcher

Branded fork of [yetone/magpie](https://github.com/yetone/magpie) (MIT). The customer app talks only to the X6 relay at `https://api.x6.ai/v1`.

Internal names stay magpie: config is still `~/.config/magpie`, provider ids, gateway tokens, and model ids `magpie/<provider>/<model>` are unchanged. Only the visible product name and the preset list change. `LICENSE` and the upstream copyright stay.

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

The preset icon is `internal/gui/assets/icons/x6.svg` (a one-tone mask, drawn by `icon()`).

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
| Disconnect | Codex's model goes back to what it was and `model_provider` is cleared. The `[model_providers.magpie]` table stays once it has been written. Upstream leaves it so a thread saved while Codex was on magpie still loads, and this fork does the same. Claude's model goes back. An `env` object that was not in the file before magpie connected, and is empty once magpie's keys are gone, is removed |

`claude1M` does not put `[1m]` on an `x6-relay/` id. Claude Code 2.1.335 treats that suffix as an unknown model and never sends the turn.

A short cap on `openai/gpt-6.2-sol-discount` returned `ok` with `finish_reason=stop`, not an empty body. Models that are listed but not callable are not filtered in advance; a call that names one the relay does not serve comes back as that 404.

## Windows package

`sh build/windows/package-relay.sh` cross-compiles the windowed app (`production,relayonly,comlauncher,packedassets,grpcnotrace`, `-H windowsgui`). WebView2 needs no cgo, so the build does not need Windows. It writes:

- `dist/RelayLauncher-Setup.exe`, an NSIS installer. It installs for the current user under `%LOCALAPPDATA%\Relay Launcher`, adds a Start menu shortcut named Relay Launcher, and an uninstaller. The program file is `RelayLauncher.exe`. `magpie.com` beside it runs that program from a terminal.
- `dist/RelayLauncher-windows-amd64.zip`, the same two programs and a short README.

A relay-only build does not check or download magpie's update feed. About shows the version and no update offer. Accepting upstream's feed would replace this program with stock magpie.

Version resources say ProductName Relay Launcher. The manifest identity stays `ai.usemagpie.magpie`. The binaries are not signed. Windows SmartScreen will warn.

Under Wine, `magpie.com version` printed `magpie relay-dev`, and `magpie.com serve` answered `GET /v1/models`. The window itself needs WebView2, which Wine does not have, so the desktop UI was not opened.

## What the window says

A `relayonly` build shows Relay Launcher on the window, the tray tooltip and menu, the header, button tooltips, and the rest of the page where the word magpie is the product. Paths (`~/.config/magpie`) and model ids (`magpie/…`) stay. The Windows program file is `RelayLauncher.exe`; `magpie.com` beside it is the terminal helper. Settings › About starts with a line: built on magpie (MIT), © yetone. The exe's icon and version resource use the X6 mark and the product name Relay Launcher. The installer wizard says the same, and its icon is that mark.

## Not done yet

- Account login. The customer pastes a relay API key.
