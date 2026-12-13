package agent

import "path/filepath"

// appFoundWherever are the agents whose desktop app HasApp finds wherever
// it is installed on Windows: Kimi Code Desktop by the folder its
// installer registered, Hermes Desktop by its MSIX package, the Factory
// App by its Squirrel folder or its uninstall entry. cliHeld's rule that
// a folder a desktop app reads is never gone on Windows (the app may be
// in a folder magpie doesn't know, as DeepSeek Harness Desktop's) is not
// for them: a ~/.hermes left by an uninstall is still a leftover there
// (#2173).
var appFoundWherever = map[string]bool{"kimi": true, "hermes": true, "droid": true}

// The desktop apps of agents whose Relay Launcher card is the CLI and
// that read the CLI's own config (relayhome's Spec.Shared): with the app
// alone installed, the card counts the agent installed (HasApp) and its
// 打开 opens the app, the same lookup (OpenInstalledApp). Each is found by
// its program, never by the config folder the CLI shares with it.

// kimiDesktop is Kimi Code Desktop (MoonshotAI/kimi-code
// apps/desktop/electron-builder.config.cjs, 1.7.0: appId
// com.kimi.code.desktop, productName Kimi Code; Kimi Code Canary,
// com.kimi.code.desktop.canary, for the canary channel). It reads
// ~/.kimi-code (config.toml, mcp.json, hooks) as the CLI does (Kimi Code
// docs, kimi-code-desktop/settings-and-extensions). Windows: an assisted
// per-user NSIS installer (oneClick false, perMachine false,
// allowToChangeInstallationDirectory), so %LOCALAPPDATA%\Programs\Kimi
// Code\Kimi Code.exe unless the user picked another folder, registered
// under the UUID v5 of the appId as dsh's is. Linux: deb and rpm into
// /opt/<productName>, executableName kimi-code (kimi-code-canary), and an
// AppImage, found by its desktop entry and the kimi-code:// scheme.
var kimiDesktop = desktopApp{
	id: "com.kimi.code.desktop", names: []string{"Kimi Code.app"},
	win: filepath.Join("Kimi Code", "Kimi Code.exe"), guid: "8e1a5331-d39b-57b9-8da5-3dc7219b2990",
	onLinux: &linuxApp{dirs: []string{"/opt/Kimi Code"}, exe: "kimi-code", name: "Kimi Code", scheme: "kimi-code"},
	more: []desktopApp{
		{id: "com.kimi.code.desktop.canary", names: []string{"Kimi Code Canary.app"},
			win: filepath.Join("Kimi Code Canary", "Kimi Code Canary.exe"), guid: "ec830adf-347a-58fb-919d-5d6525843872",
			onLinux: &linuxApp{dirs: []string{"/opt/Kimi Code Canary"}, exe: "kimi-code-canary", name: "Kimi Code Canary", scheme: "kimi-code-canary"}},
		{id: "com.kimi.code.desktop.preview", names: []string{"Kimi Code Preview.app"}},
	},
}

// hermesDesktop is Hermes Desktop (NousResearch/hermes-agent
// apps/desktop/product-identity.cjs and electron-builder.config.cjs): the
// same agent, config and sessions as the CLI (~/.hermes; on Windows
// %LOCALAPPDATA%\hermes, its MSIX running with unvirtualizedResources so
// it shares them). The released macOS bundle is the bundled variant,
// Hermes Agent.app (com.nousresearch.hermes-bundled; -canary for the
// canary), Apple Silicon only; `hermes desktop` builds the plain one,
// Hermes.app (com.nousresearch.hermes). Windows ships MSIX only: the
// Store's package NousResearchInc.HermesAgent (publisher
// CN=EE6D86E4-606F-4E38-B940-AD7248C9D519, id sznbd6dv1j3v4) and the
// .appinstaller's sideloaded NousResearch.HermesBundled (CN=Nous Research
// Inc., O=Nous Research Inc., L=Austin, S=Texas, C=US, id e60prshbsznhj),
// application id HermesBundled in both. The publisher ids are the
// PublisherId Windows derives from those names.
var hermesDesktop = desktopApp{
	id: "com.nousresearch.hermes-bundled", names: []string{"Hermes Agent.app"},
	store: "NousResearchInc.HermesAgent", publisher: "sznbd6dv1j3v4", aumidApp: "HermesBundled",
	more: []desktopApp{
		{store: "NousResearch.HermesBundled", publisher: "e60prshbsznhj", aumidApp: "HermesBundled"},
		{id: "com.nousresearch.hermes-bundled-canary", names: []string{"Hermes Agent Canary.app"},
			store: "NousResearchInc.HermesAgentCanary", publisher: "sznbd6dv1j3v4", aumidApp: "HermesBundledCanary"},
		{store: "NousResearch.HermesBundledCanary", publisher: "e60prshbsznhj", aumidApp: "HermesBundledCanary"},
		{id: "com.nousresearch.hermes", names: []string{"Hermes.app"}},
	},
}

// factoryDesktop is the Factory App, Droid's desktop app, which shares
// ~/.factory with the Droid CLI and carries a droid of its own. macOS:
// Factory.app (the Homebrew cask factory), bundle id ai.factory.desktop
// (the cask's zap list: ~/Library/Preferences/ai.factory.desktop.plist;
// older builds left com.electron.factory.plist, kept as a second id).
// Windows: a per-user Squirrel install, %LOCALAPPDATA%\Factory with
// factory-desktop.exe as its launcher and app-<version>\ beside it
// (Chocolatey's factory-desktop package; the uninstall entry Factory, by
// Factory AI, whose UninstallString is that folder's Update.exe). Linux:
// its deb's /usr/lib/factory-desktop/factory-desktop.
var factoryDesktop = desktopApp{
	id: "ai.factory.desktop", names: []string{"Factory.app"},
	squirrel: filepath.Join("Factory", "factory-desktop.exe"), uninstall: "Factory",
	onLinux: &linuxApp{dirs: []string{"/usr/lib/factory-desktop"}, exe: "factory-desktop", name: "Factory"},
	more: []desktopApp{
		{id: "com.electron.factory", names: []string{"Factory.app"}},
	},
}
