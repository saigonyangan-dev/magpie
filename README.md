<p align="center"><img src="docs/hero.png" alt="Relay Launcher. 一键登录，在本地 Agent 里使用 x6.ai. One-click login for your local agents." width="1200"></p>

<p align="right"><strong>简体中文</strong> · <a href="README.en.md">English</a></p>

<div align="center">

把这台电脑上已经装好的编程应用，接到同一个 [x6.ai](https://x6.ai) 账户。

点一次登录，再对每个应用点一次连接。请求走本机网关 `127.0.0.1:3426`。

[![Windows](https://img.shields.io/badge/Windows-安装包-0078D4?logo=windows&logoColor=white)](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-Setup.exe)
[![macOS](https://img.shields.io/badge/macOS-磁盘映像-000000?logo=apple&logoColor=white)](https://github.com/saigonyangan-dev/magpie/releases/download/v0.1.17-relay/RelayLauncher-macos.dmg)
[![v0.1.24d](https://img.shields.io/badge/release-v0.1.24d--relay-111111)](https://github.com/saigonyangan-dev/magpie/releases/latest)

</div>

## 下载

当前 Latest 版本是 **v0.1.24d-relay**。

| | 文件 | |
| --- | --- | --- |
| Windows | [RelayLauncher-Setup.exe](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-Setup.exe) | 安装包。缺少 WebView2 时会自动安装。便携包是 [RelayLauncher-windows-amd64.zip](https://github.com/saigonyangan-dev/magpie/releases/latest/download/RelayLauncher-windows-amd64.zip)，打开时也会自动安装。 |
| macOS | [RelayLauncher-macos.dmg](https://github.com/saigonyangan-dev/magpie/releases/download/v0.1.17-relay/RelayLauncher-macos.dmg) | 通用二进制（Apple 芯片和 Intel）。只有临时签名，**没有** Apple 公证。第一次打开请按住 Control 点按，再选「打开」。应用压缩包是 [RelayLauncher-macos.zip](https://github.com/saigonyangan-dev/magpie/releases/download/v0.1.17-relay/RelayLauncher-macos.zip)。 |

0.1.24 新增 Qoder CN CLI、Hermes Agent、Pi 三张卡片，每张卡都标明是 CLI 还是桌面应用；只装了 Qoder CN 桌面客户端也算已安装；Grok Build CLI 只有配置、没有程序时不再显示“已连接”，打开失败时说明缺的是哪个命令。界面换成液态玻璃风格。

0.1.23 新增 Cline、Qoder、Qwen Code、Droid 四张卡片，并带上自 v0.1.19 以来的全部修复：登录后窗口卡死、退出后无法重登、ZCode/WorkBuddy 打不开、Claude 切推理强度报 400。

Windows 安装包在 [Latest](https://github.com/saigonyangan-dev/magpie/releases/latest)。macOS 文件仍在 [v0.1.17-relay](https://github.com/saigonyangan-dev/magpie/releases/tag/v0.1.17-relay)。

## 主界面

v0.1.17 的主窗口。已安装的应用可以连接；没安装的给出厂商下载页。

| 简体中文 | English |
| --- | --- |
| <img src="docs/relay/main-zh.png" width="420" alt="Relay Launcher 0.1.17 简体中文主窗口：Codex 与 Claude 已连接"> | <img src="docs/relay/main-en.png" width="420" alt="Relay Launcher 0.1.17 English main window: Codex and Claude connected"> |

## 怎么用

1. 安装上面的 Windows 或 macOS 包，打开 Relay Launcher。
2. 点 **登录**。浏览器打开 x6.ai，登录完成后密钥留在本机，不用粘贴。登录前可以选线路：中国、全球或自动。
3. 先装好要用的编程应用。主界面上没装的那一行，**下载** 会打开厂商自己的页面。
4. 回到 Relay Launcher，对已安装的应用点 **连接**。它把该应用的配置指到本机网关，之后这个应用用的是你登录的 x6.ai 账户。
5. 已连接的应用点 **打开**。配置若在别处被改过，按钮变成 **重新接入**。

关掉窗口不会退出。Windows 上关闭收到托盘；macOS 上关闭收到菜单栏图标，最小化进程序坞。退出在托盘或菜单里，不在窗口的关闭按钮上。

## 一键连接的应用

下面这 17 张卡片就是主界面的全部名单，顺序与程序一致。每一张都能一键连接，Cherry Studio 除外：它打开的是导入链接，不写数据库。

没有单独的「只检测、还不能连接」的卡片。

共用的用法：装好应用，打开 Relay Launcher，登录 x6，再点连接。

| 应用 | 在哪里能找到 | 点「连接」之后 |
| --- | --- | --- |
| Codex（桌面版） | Windows：微软商店里的 Codex。macOS：`ChatGPT.app` 或 `Codex.app`，包标识是 `com.openai.codex`。同名的 ChatGPT 聊天应用不是这一款。 | 写入 `~/.codex/config.toml`，和 Codex 命令行共用这一份配置。 |
| Claude | Windows：微软商店 / MSIX 里的 Claude，不是「程序」文件夹里的 exe。macOS：`/Applications` 或 `~/Applications` 里的 `Claude.app`。 | 把 Claude 桌面版接到本机网关。 |
| Claude Code | Windows 和 macOS：PATH 上的 `claude` 命令。 | 写入 `~/.claude/settings.json`。 |
| Codex（命令行） | Windows 和 macOS：PATH 上的 `codex` 命令。 | 写入同一份 `~/.codex/config.toml`。 |
| Antigravity | Windows：用户目录下的 Antigravity 安装。macOS：`Antigravity.app`。 | 把 Antigravity 的网关地址改到本机。 |
| WorkBuddy | macOS：只认 `WorkBuddy.app`（`com.tencent.workbuddy.mac`）。拖进废纸篓后留下的数据文件夹不算已安装。Windows：认数据文件夹 `~/.workbuddy`（或 `WORKBUDDY_CONFIG_DIR`），不认一条单独的安装路径。 | 写入 WorkBuddy 的模型列表，请求走本机网关。 |
| DeepSeek Harness | Windows：用户安装目录里的 DeepSeek Harness。macOS：`DeepSeek Harness.app`，也可以在「应用程序」下一层文件夹里。 | 写入它的路由，默认走 Chat Completions。 |
| Gemini CLI | Windows 和 macOS：PATH 上的 Gemini CLI。 | 写入 `~/.gemini/settings.json`。 |
| Kimi Code | Windows 和 macOS：PATH 上的 Kimi Code。 | 写入 `~/.kimi/config.toml`。 |
| OpenCode | Windows 和 macOS：PATH 上的 OpenCode。 | 写入 OpenCode 的 `opencode.json`（常见位置是 `~/.config/opencode/`）。 |
| Cherry Studio | 这张卡片一直显示。macOS 上的应用是 `Cherry Studio.app`。连接不依赖先找到安装包。 | **不写数据库。** 打开 Cherry Studio 自己的供应商导入链接 `cherrystudio://providers/api-keys`。断开不会把数据库还原。 |
| Grok Build | Windows 和 macOS：`~/.grok/bin` 里的 `grok`，或 PATH 上的这个命令。这不是 Grok 聊天应用。 | 写入 `~/.grok/config.toml`。 |
| ZCode | Windows：`%LOCALAPPDATA%\Programs\ZCode\ZCode.exe`。macOS：`/Applications` 或 `~/Applications` 里的 `ZCode.app`（可执行文件是 `Contents/MacOS/ZCode`）。写过配置之后，`~/.zcode` 也算已安装。 | 同时写入 `~/.zcode/v2/config.json` 和 `provider_config.json`。 |
| Cline | Windows 和 macOS：PATH 上的 `cline` 命令，数据目录 `~/.cline`。 | 写入 `~/.cline/data/settings/providers.json`，并在旁边写 `models.json`。 |
| Qoder | Windows 和 macOS：PATH 上的 Qoder 命令，或 `~/.qoder`（CN 版用 `~/.qoder-cn`）。 | 写入 `~/.qoder/settings.json`。 |
| Qwen Code | Windows 和 macOS：PATH 上的 `qwen` 命令（Gemini CLI 的分支）。 | 写入 `~/.qwen/settings.json`。 |
| Droid | Windows 和 macOS：PATH 上的 `droid` 命令（Factory CLI）。 | 写入 `~/.factory/settings.json`。 |

Codex 的两张卡片不会无故叠在一起：只装了桌面版就只显示桌面版，只装了命令行就只显示命令行，两个都在就两张都显示，两个都没有就只留桌面版那张「未安装」。

从访达或程序坞打开时，macOS 会再读一次登录 shell 的 PATH，所以 Homebrew 或 npm 装的命令行也能被找到。

## 语言

系统语言是任意 `zh-*` 时，窗口用中文：`zh-TW`、`zh-HK`、`zh-Hant` 用繁体，其他中文用简体。其余系统语言用英文。

设置里可以改。0.1.17 的四个选项是 **跟随 Windows**、**简体中文**、**繁體中文**、**English**。macOS 上第一项的文字也是「跟随 Windows」，它读的仍是系统语言。选了简体、繁体或 English 之后，以设置为准。

## 文件放在哪

| | Windows | macOS |
| --- | --- | --- |
| 设置 | `%USERPROFILE%\.config\relay-launcher` | `~/.config/relay-launcher` |
| 日志 | `%LOCALAPPDATA%\relay-launcher\logs` | `~/Library/Logs/relay-launcher` |
| 网关 | `127.0.0.1:3426` | `127.0.0.1:3426` |

规则带签名。校验通过后新规则立即生效，不用重装。

---

Built on magpie (MIT), © yetone.

能力规则包含 ZCode（Apache-2.0），© Z.ai。
