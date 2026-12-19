<p align="center"><img src="docs/hero.png" alt="Relay Launcher. 一键登录，在本地 Agent 里使用 x6.ai. One-click login for your local agents." width="1200"></p>

<p align="right"><strong>简体中文</strong> · <a href="README.en.md">English</a></p>

<div align="center">

把这台电脑上已经装好的编程应用，接到同一个 [x6.ai](https://x6.ai) 账户。

点一次登录，再对每个应用点一次连接。请求走本机网关 `127.0.0.1:3426`。

[![Windows](https://img.shields.io/badge/Windows-安装包-0078D4?logo=windows&logoColor=white)](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-Setup.exe)
[![macOS](https://img.shields.io/badge/macOS-磁盘映像-000000?logo=apple&logoColor=white)](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-macos.dmg)
[![v0.1.30](https://img.shields.io/badge/release-v0.1.30--relay-111111)](https://github.com/saigonyangan-dev/magpie/releases/latest)

</div>

## 下载

当前 Latest 版本是 **v0.1.30-relay**。

| | 文件 | |
| --- | --- | --- |
| Windows | [RelayLauncher-Setup.exe](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-Setup.exe) | 安装包，推荐。缺少 WebView2 时会自动安装。便携版是 [RelayLauncher-windows-amd64.zip](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-windows-amd64.zip)。 |
| macOS | [RelayLauncher-macos.dmg](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-macos.dmg) | 通用版（Apple 芯片和 Intel）。只有临时签名，**没有** Apple 公证。第一次打开请在「应用程序」里按住 Control 点按，再选「打开」。应用压缩包是 [RelayLauncher-macos.zip](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-macos.zip)。 |

两个系统的文件都在 [Latest](https://github.com/saigonyangan-dev/magpie/releases/latest)，每个文件的 SHA-256 见发布页。

### 自动更新

从 v0.1.24d 起，Relay Launcher 自己检查新版本：启动后和每 6 小时一次。有新版时首页出现 **升级并重启**，窗口收在托盘或菜单栏时会弹系统通知。点一下就在本机下载、校验、安装，几秒后自动重启，不用再手动下载安装包。设置 → 升级 里可以随时 **检查更新**。

更新清单用独立的发布密钥签名，安装前还会核对文件的 SHA-256，任何一项不符都不会安装。0.1.23 及更早的版本没有自动更新，请手动装一次 v0.1.24d。macOS 上请把应用放在「应用程序」里，以便它能替换自己。

### 最近更新

- **0.1.30**：已接入应用的模型列表自动保持最新：登录状态下启动时与每 30 分钟拉取一次 X6 模型列表，有新模型时自动写入已接入的应用（WorkBuddy 等，需彻底退出该应用再打开），点右上角「更新」后也会同步；修复退出登录后再登录浏览器没弹出、按钮一直灰着：Windows 换用更可靠的方式打开登录页，等待时显示「浏览器没打开？重新打开 · 复制链接 · 取消」，等待中再点登录会重新打开同一页面。
- **0.1.29**：修复 Gemini CLI 0.73 在新项目（未受信任的目录）里读不到启动器写入的 key、反复要求填 GEMINI_API_KEY：接入时关闭 Gemini 的文件夹信任，断开或换回原模型时还原你自己的设置；没有默认推理档位的模型（Kimi Code、Droid、WorkBuddy 等）默认用 high，不再默认最高的 max（更快、更省）；日志里的规则地址改为显示实际请求的仓库地址（之前误显示为不存在的 RelayLauncher 仓库）；识别 OpenCode 桌面版（只装桌面版也算已安装，卡片标明 CLI / 桌面版 / CLI + 桌面版，装了桌面版时「打开」优先开桌面版，接入后会一并重启桌面版与后台服务）；识别 Kimi Code、Hermes Agent、Droid（Factory）的桌面版（没有 CLI 时「打开」直接开桌面版）；识别更多安装路径（Kimi/Grok/Codex/Qwen/Pi 官方安装脚本目录、npm 版 Grok Build、Volta/asdf/mise/pnpm/yarn、MacPorts、Nix、Scoop、WinGet 等）；GPT-6.3 Astra 支持持续档（Persistent：档位列表末尾新增「持续」，经启动器发往中转站时用 Responses 的 reasoning.effort=disabled，不会成为默认档）；内置规则 2026-12-15.1。
- **0.1.28**：修复对话历史里出现空白助手消息时，转成 Responses 请求报 400（`content` 为 null）；规则拉取失败后 1、2、5、10 分钟内重试，不再等一小时，并新增国内可访问的 jsDelivr 镜像（同样验签），旧镜像或旧缓存不会覆盖更新的规则；拉取结果写进 app.log；WorkBuddy 默认上下文改为 200K（1M 仍可在菜单里选），长对话会正常压缩；内置规则更新到 2026-12-13.1（gpt-6.3-astra 优先走 Chat）。
- **0.1.27**：登录后正在加载模型列表时，「连接」按钮会变灰并显示「正在加载模型…」，不再像黄色按钮点不动；模型列表拉取失败时会在主界面提示原因和处理办法（重新登录，或检查本机能否访问 X6）。
- **0.1.26**：修复 0.1.25 设置页打开即报错「kv is not defined」；装在自定义目录的应用也能通过系统登记的安装位置找到并打开（WorkBuddy / WorkBuddy AI、ZCode、Cherry Studio、Claude、Antigravity、dsh、Grok、Pi/OpenCode）；启动器启动时只重新打开桌面应用，退出前已在运行的命令行会话不再被结束，只有启动器关闭期间新开的命令行会重启（尽量回到原工作目录）；Codex 的 Fast 模式在退出重启后保持开启；主界面新增一行提示：接入后模型调不通时，请彻底退出该 Agent 应用再重新打开。
- **0.1.25**：点「连接」或「重新接入」后，自动强制结束正在运行的该应用（桌面端和命令行），桌面应用随即重新打开，命令行开一个新终端，新配置立即生效，不用再手动退出重开。退出启动器时默认把已连接的应用恢复成原来的设置，下次启动自动重新连接（设置 › 退出时 可关）。
- **0.1.24d**：内置自动更新；新增 Qoder CN CLI、Hermes Agent、Pi 三张卡片；每张卡标明 CLI 或桌面应用，CLI 与桌面端共用配置的标「CLI · 桌面应用通用」；Codex 合并成一张卡；界面换成液态玻璃风格。
- **0.1.23**：新增 Cline、Qoder、Qwen Code、Droid 四张卡片，并修复登录后窗口卡死、退出后无法重登、ZCode/WorkBuddy 打不开、Claude 切推理强度报 400。

## 主界面

v0.1.24d 的主窗口。已连接的应用直接打开；已安装的点连接；没安装的给出厂商下载页。

| 简体中文 | English |
| --- | --- |
| <img src="docs/relay/main-zh.png" width="420" alt="Relay Launcher 0.1.24d 简体中文主窗口"> | <img src="docs/relay/main-en.png" width="420" alt="Relay Launcher 0.1.24d English main window"> |

## 怎么用

1. 安装上面的 Windows 或 macOS 包，打开 Relay Launcher。
2. 点 **登录**。浏览器打开 x6.ai，登录完成后密钥留在本机，不用粘贴。登录前可以选线路：中国、全球或自动。
3. 先装好要用的编程应用。主界面「未安装」里的应用，点 **下载** 会打开厂商自己的页面。
4. 回到 Relay Launcher，对「已安装，未连接」里的应用点 **连接**。它把该应用的配置指到本机网关，之后这个应用用的是你登录的 x6.ai 账户。
5. 连接时如果该应用正开着，启动器会直接结束它再重新打开（命令行会开一个新终端），正在进行的对话会被中断。已连接的应用点 **打开**。配置若在别处被改过，按钮变成 **重新接入**。

关掉窗口不会退出。Windows 上关闭收到托盘；macOS 上关闭收到菜单栏图标，最小化进程序坞。退出在托盘或菜单里。

## 一键连接的应用

主界面按「已连接 / 已安装，未连接 / 未安装」分组。每张卡标明 **CLI** 或 **桌面应用**；CLI 和桌面端共用同一份配置的，标 **CLI · 桌面应用通用**，装了任何一端都算已安装，连接一次两端都生效。

除 Cherry Studio 外每一张都能一键连接：Cherry Studio 打开的是它自己的导入链接，不写数据库。

| 应用 | 类型 | 在哪里能找到 | 点「连接」之后 |
| --- | --- | --- | --- |
| Codex | CLI · 桌面应用通用 | 桌面版：Windows 微软商店里的 Codex；macOS `ChatGPT.app` 或 `Codex.app`（`com.openai.codex`）。命令行：PATH 上的 `codex`。 | 写入 `~/.codex/config.toml`，两端共用。装了桌面版时只显示一张卡。 |
| Claude | 桌面应用 | Windows：微软商店 / MSIX 里的 Claude。macOS：`Claude.app`。 | 把 Claude 桌面版接到本机网关。 |
| Claude Code | CLI | PATH 上的 `claude`。 | 写入 `~/.claude/settings.json`。 |
| Hermes Agent | CLI · 桌面应用通用 | PATH 上的 `hermes`。 | 写入 Hermes 的配置，CLI 与桌面端共用。 |
| Pi | CLI | PATH 上的 `pi`。 | 写入 Pi 的模型配置。 |
| Antigravity | 桌面应用 | Windows：用户目录下的安装。macOS：`Antigravity.app`。 | 把网关地址改到本机。 |
| WorkBuddy | 桌面应用 | macOS：`WorkBuddy.app`（`com.tencent.workbuddy.mac`）。Windows：数据文件夹 `~/.workbuddy`（或 `WORKBUDDY_CONFIG_DIR`）。 | 写入模型列表，请求走本机网关。 |
| DeepSeek Harness | CLI · 桌面应用通用 | Windows：用户安装目录。macOS：`DeepSeek Harness.app`。 | 写入它的路由，默认走 Chat Completions。 |
| Gemini CLI | CLI | PATH 上的 Gemini CLI。 | 写入 `~/.gemini/settings.json`。 |
| Kimi Code | CLI · 桌面应用通用 | PATH 上的 Kimi Code。 | 写入 `~/.kimi/config.toml`。 |
| OpenCode | CLI · 桌面应用通用 | PATH 上的 OpenCode。 | 写入 `opencode.json`（常见位置 `~/.config/opencode/`）。 |
| Cherry Studio | 桌面应用 | 一直显示。macOS 上是 `Cherry Studio.app`。 | **不写数据库。** 打开导入链接 `cherrystudio://providers/api-keys`。 |
| Grok Build CLI | CLI | `~/.grok/bin` 里的 `grok`，或 PATH 上的这个命令。不是 Grok 聊天应用。只有配置、没有程序时不算已连接。 | 写入 `~/.grok/config.toml`。 |
| ZCode | 桌面应用 | Windows：`%LOCALAPPDATA%\Programs\ZCode\ZCode.exe`。macOS：`ZCode.app`。 | 写入 `~/.zcode/v2/config.json` 和 `provider_config.json`。 |
| Cline | CLI | PATH 上的 `cline`，数据目录 `~/.cline`。 | 写入 `~/.cline/data/settings/providers.json` 和 `models.json`。 |
| Qoder CLI | CLI | PATH 上的 Qoder 命令，或 `~/.qoder`。 | 写入 `~/.qoder/settings.json`。 |
| Qoder CN CLI | CLI | `qoderclicn` 命令。只有 `~/.qoder-cn` 文件夹不算已安装。 | 写入 `~/.qoder-cn/settings.json`。 |
| Qwen Code | CLI | PATH 上的 `qwen`。 | 写入 `~/.qwen/settings.json`。 |
| Droid | CLI · 桌面应用通用 | PATH 上的 `droid`（Factory）。 | 写入 `~/.factory/settings.json`。 |

从访达或程序坞打开时，macOS 会再读一次登录 shell 的 PATH，所以 Homebrew 或 npm 装的命令行也能被找到。

## 语言

系统语言是任意 `zh-*` 时，窗口用中文：`zh-TW`、`zh-HK`、`zh-Hant` 用繁体，其他中文用简体。其余系统语言用英文。设置 → 语言 可以改成 **跟随系统**、**简体中文**、**繁體中文** 或 **English**。

## 文件放在哪

| | Windows | macOS |
| --- | --- | --- |
| 设置 | `%USERPROFILE%\.config\relay-launcher` | `~/.config/relay-launcher` |
| 日志 | `%LOCALAPPDATA%\relay-launcher\logs` | `~/Library/Logs/relay-launcher` |
| 网关 | `127.0.0.1:3426` | `127.0.0.1:3426` |

能力规则带签名。校验通过后新规则立即生效，不用重装；程序本身的新版本走上面的自动更新。

---

Built on magpie (MIT), © yetone.

能力规则包含 ZCode（Apache-2.0），© Z.ai。
