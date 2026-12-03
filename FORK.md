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

## Not done yet

- End-to-end check with a real X6 API key: save the key, confirm `GET /v1/models`, then launch Codex and Claude Code through the local gateway. No key was available here, and this tree was not pointed at the live relay.
- Installers, tray name, window icon, and the About page still say magpie. Do not rename internal identifiers while doing that.
- Account login is not implemented. The customer pastes a relay API key. The relay's login API is unknown.
