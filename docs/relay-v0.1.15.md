# Relay Launcher 0.1.15

Signed rules revision `2026-12-04.11`. The launcher fetches them from GitHub first
(`https://raw.githubusercontent.com/saigonyangan-dev/magpie/cursor/relay-launcher-82fa/rules/relay-rules.json`),
then `https://x6.ai/relay/rules.json` if that mirror is still set, then the last
file that verified, then the copy in the binary.

Each model has `upstream_protocol`: the winner and a fallback from a live probe
of streaming text, tools, and an image, on chat, Responses, and Anthropic.
Claude models are asked on Messages. `gemini-4-argon` is asked on Responses.
`gpt-5.6-sol`, `gpt-5.6-terra`, and `gpt-6.2-sol` are asked on Messages:
Responses returned an error object for a tool call, and Messages answered
text, tools, and an image. Chat is their fallback. A direct probe of the
other models found every protocol that answered did so for text, tools,
and an image, so their order is unchanged. Twelve models answered 502 on
chat, Responses, and Messages together (Opus 4.5, Opus 4.6, MiniMax M3.1
Flash, Qwen 3.7 Max, Qwen 3.8 Flash, Qwen 3.8 Max, Hy3, Hy4, and the four
MiMo ids). That is x6 being down for them, not a protocol miss, and they
stay listed on the order they already had.
The gateway translates the agent's own API onto that protocol. No model is
hidden because one protocol failed.

A streaming Chat request asks the relay for a usage frame. When a reply
still has none, the gateway adds an estimated prompt and completion count
in the client's field names, streaming and not, so an agent that compacts
from usage still moves its window. A request whose `max_tokens` (or the
field that protocol uses) is above the model's listed maximum is lowered
to that maximum, so the relay is not asked for more than it publishes.
A whitespace-only user turn is sent as `.`. A model marked text-only
(vision false, or an image strip) is listed that way, and an image that
still arrives is replaced with a note. `deepseek-v4-pro`, `hy3` and
`glm-5.3` are text-only: the vendor's guide says so, and x6's list gives
them text alone. Grok 4.5, 4.6 and 4.7 and Qwen 3.8 read a real image on
the relay (a 64×64 PNG; a 1×1 pixel is under Grok's and Qwen's minimum
and was the earlier 400). They are not stripped. A stream of
only keepalive comments is asked again at 15s, including while the
client is being kept alive, and the next protocol in the model's list
is tried before the client's timeout.

`tencent/hy4-discount` is listed with image input. x6's model list and
Tencent's guide both say it reads images. Live image calls came back
`服务暂时不可用` or `Request failed`, which is the relay being busy, not a
refusal of the picture. The image is sent. That 400 is asked again on the
same account before the agent sees it, and the matrix asks the pair again
when the words still say busy. A 502 or 503 after those tries is x6, and
the model stays listed.

Claude Code logs `unrecognized_model` for every `mythos-x6-` id and
still answers. Putting a real Claude id in the alias removes the log
and forces that model's effort table, so the alias stays. The log is
cosmetic.

Publish a new revision with the private key kept outside the repo:

```
go run ./cmd/relay-rules pack -key <private-key-file> -revision <label>
```

Commit `rules/relay-rules.json`, its `.sig`, and the copies under
`internal/caps/bundled/`. Push the branch the primary URL names.

The published Windows files are `RelayLauncher-Setup.exe` (it downloads the
Evergreen WebView2 bootstrapper when the runtime is missing) and
`RelayLauncher-windows-amd64.zip`. `RELAY_OFFLINE=1` still builds the offline
installer; that file is not published.

## 43-model discrepancy

| Model | Probe text | Probe image | Probe tools | X6 efforts | ZCode | Docs | Magpie | Resolved | Upstream |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `anthropic/claude-fable-5-1-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | low,medium,high,xhigh,max; vision true | — | — | low,medium,high,xhigh,max default max | anthropic,chat |
| `anthropic/claude-fable-5-2-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | — | — | — | low,medium,high,xhigh,max default max | anthropic,responses |
| `anthropic/claude-fable-5-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | low,medium,high,xhigh,max; vision true | — | — | low,medium,high,xhigh,max default max | anthropic,chat |
| `anthropic/claude-haiku-5-5-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | low,medium,high,xhigh,max; vision true | — | — | low,medium,high,xhigh,max default max | anthropic,chat |
| `anthropic/claude-opus-4-5-discount` | low 502, high 502 | 502 | 502 | low,medium,high | — | — | — | low,medium,high default high | anthropic,responses |
| `anthropic/claude-opus-4-6-discount` | low 502, high 502 | 502 | 502 | low,medium,high,max | — | — | — | low,medium,high,max default max | anthropic,responses |
| `anthropic/claude-opus-4-7-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | — | — | — | low,medium,high,xhigh,max default max | anthropic,chat |
| `anthropic/claude-opus-4-8-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | — | — | — | low,medium,high,xhigh,max default max | anthropic,responses |
| `anthropic/claude-opus-5-5-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | — | — | — | low,medium,high,xhigh,max default max | anthropic,chat |
| `anthropic/claude-opus-5-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | low,medium,high,xhigh,max; vision true | — | — | low,medium,high,xhigh,max default max | anthropic,chat |
| `anthropic/claude-sonnet-5-5-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | — | — | — | low,medium,high,xhigh,max default max | anthropic,responses |
| `anthropic/claude-sonnet-5-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | low,medium,high,xhigh,max; vision true | — | — | low,medium,high,xhigh,max default max | anthropic,chat |
| `deepseek/deepseek-flash-discount` | low 200, high 200 | 200 | 200 | low,high,max | low,high,max; vision true | — | — | low,high,max default max | anthropic,chat |
| `deepseek/deepseek-v4-pro-discount` | low 200, high 200 | 200 | 200 | low,high,max | high,max; vision false | — | — | high,max default max (1 conflicts) | responses,anthropic |
| `google/gemini-4-argon-default` | low 200, high 200 | err | 200 | low,medium,high | — | — | — | low,medium,high default high | responses,chat |
| `google/gemini-4-carbon-default` | low 200, high 200 | 200 | 200 | low,medium,high | — | — | — | low,medium,high default high | responses,chat |
| `google/gemini-4-hydrogen-default` | low 200, high 200 | 200 | 200 | low,medium,high | — | — | — | low,medium,high default high | anthropic,responses |
| `minimax/minimax-m3.1-flash-discount` | low 502, high 502 | 502 | 502 | low,medium,high,xhigh,max | max; vision true | — | — | max default max (1 conflicts) | chat,responses |
| `moonshot/kimi-k3-discount` | low 200, high 200 | 200 | 200 | low,high,max | max; vision true | — | — | max default max (1 conflicts) | responses,anthropic |
| `moonshot/kimi-k3.1-pro-discount` | low 200, high 200 | 200 | 200 | low,high,max | max; vision true | — | — | max default max (1 conflicts) | chat,anthropic |
| `openai/gpt-5.6-sol-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | — | — | — | low,medium,high,xhigh,max default max | responses,anthropic |
| `openai/gpt-5.6-terra-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | — | — | — | low,medium,high,xhigh,max default max | responses,anthropic |
| `openai/gpt-6-astra-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | low,medium,high,xhigh,max; vision true | — | — | low,medium,high,xhigh,max default max | chat,anthropic |
| `openai/gpt-6-sol-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | — | — | — | low,medium,high,xhigh,max default max | anthropic,responses |
| `openai/gpt-6.1-sol-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | low,medium,high,xhigh,max; vision true | — | — | low,medium,high,xhigh,max default max | responses,anthropic |
| `openai/gpt-6.1-terra-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | none,low,medium,high,xhigh,max; vision true | — | — | none,low,medium,high,xhigh,max default max (1 conflicts) | anthropic,chat |
| `openai/gpt-6.2-astra-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | — | — | — | low,medium,high,xhigh,max default max | chat,responses |
| `openai/gpt-6.2-sol-discount` | low 200, high 200 | 200 | 200 | low,medium,high,xhigh,max | — | — | — | low,medium,high,xhigh,max default max | responses,anthropic |
| `qwen/qwen3.7-max-discount` | low 502, high 502 | 502 | 502 | — | vision false | — | — | no efforts | chat,responses |
| `qwen/qwen3.8-flash-discount` | low 502, high 502 | 502 | 502 | — | low,medium,xhigh; vision true | — | — | low,medium,xhigh default xhigh | chat,responses |
| `qwen/qwen3.8-max-discount` | low 502, high 502 | 502 | 502 | low,medium,high | low,medium,xhigh; vision true | — | — | low,medium,xhigh default xhigh (1 conflicts) | chat,responses |
| `tencent/hy3-discount` | low 502, high 502 | 502 | 502 | — | none,high | — | — | none,high default high | chat,responses |
| `tencent/hy4-discount` | low 502, high 502 | 502 | 502 | — | — | — | — | no efforts | chat,responses |
| `xai/grok-4.5-discount` | low 200, high err | 400 | 200 | low,medium,high | — | — | — | low,medium,high default high | chat,anthropic |
| `xai/grok-4.6-discount` | low 200, high 200 | 400 | 200 | low,medium,high,xhigh | low,medium,high,xhigh; vision true | — | — | low,medium,high,xhigh default xhigh | anthropic,chat |
| `xai/grok-4.7-discount` | low 200, high 200 | 400 | 200 | low,medium,high,xhigh | low,medium,high,xhigh; vision true | — | — | low,medium,high,xhigh default xhigh | chat,anthropic |
| `xiaomi/mimo-v2.5-discount` | low 502, high 502 | 502 | 502 | — | vision true | — | — | no efforts | chat,responses |
| `xiaomi/mimo-v2.5-pro-discount` | low 502, high 502 | 502 | 502 | — | vision false | — | — | no efforts | chat,responses |
| `xiaomi/mimo-v2.6-flash-discount` | low 502, high 502 | 502 | 502 | — | vision true | — | — | no efforts | chat,responses |
| `xiaomi/mimo-v2.6-pro-discount` | low 502, high 502 | 502 | 502 | — | vision true | — | — | no efforts | chat,responses |
| `zhipu/glm-5.3-discount` | low 200, high 200 | 400 | 200 | low,high,max | low,high,max; vision false | low,high,max; thinking forced | — | low,high,max default max thinking forced | chat,responses |
| `zhipu/glm-5.3-flash-discount` | low 200, high 200 | 200 | 200 | low,high,max | low,high,max; vision true | low,high,max; thinking forced | — | low,high,max default max thinking forced | responses,chat |
| `zhipu/glm-5.4-discount` | low 200, high 200 | 200 | 200 | — | — | low,high,max; thinking forced; vision true | — | low,high,max default max thinking forced | responses,chat |

## Agent layer

| Agent | Protocol | Effort | Efforts the agent can name | Config |
| --- | --- | --- | --- | --- |
| Claude Code (`claude`) | anthropic `/v1/messages` | output_config.effort | low,medium,high,xhigh,max | `~/.claude/settings.json` |
| Claude Desktop (`claude-desktop`) | anthropic `/v1/messages` | model row <alias>:<level> | model's own | `gateway /v1/models` |
| Codex (`codex`) | responses `/v1/responses` | reasoning.effort | none,minimal,low,medium,high,xhigh,max | `~/.codex/config.toml` |
| Gemini CLI (`gemini`) | gemini `/v1beta/models/{model}:streamGenerateContent` | generationConfig.thinkingConfig.thinkingLevel | low,medium,high | `~/.gemini/settings.json` |
| OpenCode (`opencode`) | chat `/v1/chat/completions` | reasoning_effort | low,medium,high,xhigh,max | `opencode.json` |
| Cherry Studio (`cherrystudio`) | chat `/v1/chat/completions` | reasoning_effort | low,medium,high,xhigh,max | `cherrystudio://providers/api-keys` |
| Antigravity (`antigravity`) | chat `/v1/chat/completions` | reasoning_effort | low,medium,high | `Antigravity gateway settings` |
| Kimi Code (`kimi`) | chat `/v1/chat/completions` | reasoning_effort | low,medium,high | `~/.kimi/config.toml` |
| WorkBuddy (`workbuddy`) | chat `/v1/chat/completions` | reasoning_effort | low,medium,high,max | `WorkBuddy models json` |
| DeepSeek Harness (`dsh`) | chat `/v1/chat/completions` | reasoning_effort | low,medium,high,max | `dsh routes yaml` |

## Overrides

None.
