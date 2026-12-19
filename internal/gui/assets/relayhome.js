// Relay Launcher's main screen. Loaded for every build and does nothing
// unless this page is Relay Launcher.
(function () {
  var on = window.relayFixture || (window.bootPrefs && bootPrefs.product === "Relay Launcher");
  if (!on) return;
  var css = document.createElement("link");
  css.rel = "stylesheet";
  css.href = "relayhome.css";
  document.head.appendChild(css);
  document.documentElement.classList.add("relay-on");
  // The real liquid glass (plugins/relay/glass.js) lays itself under the
  // panes and buttons after each draw. Until it loads, and without WebGL2,
  // the CSS look stands in. Headless tests draw without it.
  if (!window.relayFixture || window.relayGlassPreview) {
    var glassJS = document.createElement("script");
    glassJS.src = "plugins/relay/glass.js";
    glassJS.onload = function () { glassUp(); };
    document.head.appendChild(glassJS);
  }

  var TEXT = {
    en: {
      loginTitle: "Sign in to X6",
      groupOn: "Connected", groupOff: "Installed, not connected", groupMissing: "Not installed", justNow: "Just connected", org: "Organization", program: "App", uiLang: "Interface",
      refresh: "Refresh", pay: "Recharge", settings: "Settings", back: "Back",
      login: "Log in", retry: "Try again", line: "Route", china: "China", global: "Global", auto: "Auto",
      connected: "Connected", off: "Not connected", changed: "Config changed elsewhere",
      missing: "Not installed", installed: "Installed", unsupported: "Not supported yet",
      open: "Open", connect: "Connect", again: "Connect again", download: "Download",
      balance: "Balance", account: "Account", version: "Version", rules: "Rules", language: "Language",
      follow: "Follow system", logout: "Log out",
      loginLead: "After you log in, installed apps appear here. One click connects them.",
      loginFail: "Sign-in did not finish.",
      loginWait: "Waiting for the browser…", notOpen: "Browser didn't open?", reopen: "Open again", copyLink: "Copy link", copied: "Copied", cancel: "Cancel",
      loginWhy: "The browser was closed, or X6 did not return an account. The route you picked is unchanged.",
      rulesNote: "A verified signature applies at once. No reinstall.",
      langNote: "Chinese Windows (zh-*) uses Chinese. Every other language uses English.",
      updating: "Updating…", rulesKept: "Still using the last rules.", modelsKept: "Still using the last model list.",
      just: " connected",
      minimize: "Minimize", close: "Close",
      relogin: "Sign in again to refresh the balance.",
      loading: "Loading models…", modelsFail: "Couldn't load the model list. Sign in again, or check that this computer can reach X6.",
      orgDefault: "Default organization",
      cliTag: "CLI", appTag: "Desktop app", sharedTag: "CLI · Desktop app",
      variantCli: "CLI", variantApp: "Desktop", variantBoth: "CLI + Desktop", verCli: "CLI {v}", verApp: "Desktop {v}",
      noCommand: "{name} is not installed here: install its CLI, or add it to PATH.",
      updAvail: "Version {v} is available.", updGo: "Update and restart", updDl: "Downloading the update… {p}%",
      updInst: "Installing. Relay Launcher restarts in a moment.", updFail: "The update did not finish.", updRetry: "Try again",
      updLabel: "Updates", updCheck: "Check now", updLatest: "Up to date", updChecking: "Checking…", updNew: "{v} available",
      updNote: "Checks for a new version on start and every 6 hours. The update installs in place; no setup to download.",
      reopenHint: "If models don't respond after connecting, fully quit the agent app (including tray and background processes) and reopen it.",
      quitLabel: "On quit", quitRestore: "Put apps back", quitOn: "On", quitOff: "Off",
      quitNote: "On: quitting puts every connected app back to its own settings, and the next start connects them again. Off: they stay pointed at the launcher and can't reach it until you open it again."
    },
    zh: {
      loginTitle: "登录 X6",
      groupOn: "已连接", groupOff: "已安装，未连接", groupMissing: "未安装", justNow: "刚刚接入", org: "组织", program: "程序", uiLang: "界面语言",
      refresh: "更新", pay: "充值", settings: "设置", back: "返回",
      login: "登录", retry: "再试一次", line: "线路", china: "中国", global: "全球", auto: "自动",
      connected: "已连接", off: "未连接", changed: "配置在别处被改过",
      missing: "未安装", installed: "已安装", unsupported: "暂不支持接入",
      open: "打开", connect: "连接", again: "重新接入", download: "下载",
      balance: "余额", account: "账户", version: "版本", rules: "规则", language: "语言",
      follow: "跟随系统", logout: "退出登录",
      loginLead: "登录后，已安装的应用会显示在这里。点一下即可接入。",
      loginFail: "登录没有完成。",
      loginWait: "正在等待浏览器登录…", notOpen: "浏览器没打开？", reopen: "重新打开", copyLink: "复制链接", copied: "已复制", cancel: "取消",
      loginWhy: "浏览器被关掉了，或 X6 没有返回账户。选中的线路还在。",
      rulesNote: "签名校验通过后立即生效，不用重装。",
      langNote: "系统为中文（zh-*）时显示中文，其他显示英文。",
      updating: "正在更新…", rulesKept: "仍使用上一份规则。", modelsKept: "仍使用上次的模型列表。",
      just: "已接入 ",
      minimize: "最小化", close: "关闭",
      relogin: "请重新登录以刷新余额。",
      loading: "正在加载模型…", modelsFail: "模型列表没有拉到。请重新登录；如仍失败，请检查本机能否访问 X6。",
      orgDefault: "默认组织",
      cliTag: "CLI", appTag: "桌面应用", sharedTag: "CLI · 桌面应用通用",
      variantCli: "CLI", variantApp: "桌面版", variantBoth: "CLI + 桌面版", verCli: "CLI {v}", verApp: "桌面版 {v}",
      noCommand: "未找到 {name} 的命令：请先安装 CLI，或把它加入 PATH。",
      updAvail: "新版本 {v} 已发布。", updGo: "升级并重启", updDl: "正在下载新版本… {p}%",
      updInst: "正在安装，马上自动重启。", updFail: "升级没有完成。", updRetry: "重试",
      updLabel: "升级", updCheck: "检查更新", updLatest: "已是最新", updChecking: "正在检查…", updNew: "有新版本 {v}",
      updNote: "启动时和每 6 小时自动检查新版本。升级在本机直接完成，不用重新下载安装包。",
      reopenHint: "接入后如果模型调不通，请彻底退出该Agent应用（包括托盘和后台进程），再重新打开",
      quitLabel: "退出时", quitRestore: "恢复应用设置", quitOn: "开", quitOff: "关",
      quitNote: "开：退出启动器时把已连接的应用恢复成原来的设置，下次启动自动重新连接。关：应用仍指向启动器，启动器没开时连不上。"
    },
    "zh-TW": {
      loginTitle: "登入 X6",
      groupOn: "已連線", groupOff: "已安裝，未連線", groupMissing: "未安裝", justNow: "剛剛接入", org: "組織", program: "程式", uiLang: "介面語言",
      refresh: "更新", pay: "充值", settings: "設定", back: "返回",
      login: "登入", retry: "再試一次", line: "線路", china: "中國", global: "全球", auto: "自動",
      connected: "已連線", off: "未連線", changed: "設定在別處被改過",
      missing: "未安裝", installed: "已安裝", unsupported: "暫不支援接入",
      open: "打開", connect: "連線", again: "重新接入", download: "下載",
      balance: "餘額", account: "帳戶", version: "版本", rules: "規則", language: "語言",
      follow: "跟隨系統", logout: "登出",
      loginLead: "登入後，已安裝的應用會顯示在這裡。點一下即可接入。",
      loginFail: "登入沒有完成。",
      loginWait: "正在等待瀏覽器登入…", notOpen: "瀏覽器沒打開？", reopen: "重新打開", copyLink: "複製連結", copied: "已複製", cancel: "取消",
      loginWhy: "瀏覽器被關掉了，或 X6 沒有返回帳戶。選中的線路還在。",
      rulesNote: "簽名驗證通過後立即生效，不用重裝。",
      langNote: "中文系統（zh-*）顯示中文，其他語言顯示英文。",
      updating: "正在更新…", rulesKept: "仍使用上一份規則。", modelsKept: "仍使用上次的模型清單。",
      just: "已接入 ",
      minimize: "最小化", close: "關閉",
      relogin: "請重新登入以刷新餘額。",
      loading: "正在載入模型…", modelsFail: "模型清單沒有拉到。請重新登入；如仍失敗，請檢查本機能否連到 X6。",
      orgDefault: "預設組織",
      cliTag: "CLI", appTag: "桌面應用", sharedTag: "CLI · 桌面應用通用",
      variantCli: "CLI", variantApp: "桌面版", variantBoth: "CLI + 桌面版", verCli: "CLI {v}", verApp: "桌面版 {v}",
      noCommand: "找不到 {name} 的命令：請先安裝 CLI，或把它加入 PATH。",
      updAvail: "新版本 {v} 已發佈。", updGo: "升級並重新啟動", updDl: "正在下載新版本… {p}%",
      updInst: "正在安裝，馬上自動重新啟動。", updFail: "升級沒有完成。", updRetry: "重試",
      updLabel: "升級", updCheck: "檢查更新", updLatest: "已是最新", updChecking: "正在檢查…", updNew: "有新版本 {v}",
      updNote: "啟動時和每 6 小時自動檢查新版本。升級在本機直接完成，不用重新下載安裝程式。",
      reopenHint: "接入後如果模型呼叫失敗，請徹底結束該Agent應用（包括系統匣與背景程序），再重新開啟",
      quitLabel: "退出時", quitRestore: "還原應用設定", quitOn: "開", quitOff: "關",
      quitNote: "開：退出啟動器時把已連接的應用還原成原本的設定，下次啟動自動重新連接。關：應用仍指向啟動器，啟動器沒開時連不上。"
    }
  };

  function lang() {
    var raw = (document.documentElement.lang || (window.bootPrefs && bootPrefs.lang) || "zh").toLowerCase().replace(/_/g, "-");
    if (/^zh-(tw|hk|mo|hant)\b/.test(raw)) return "zh-TW";
    if (raw.indexOf("zh") === 0) return "zh";
    return "en";
  }
  function say(key) { return (TEXT[lang()] || TEXT.en)[key]; }
  function kv(k, v, cls) { return '<div class="rh-block"><div class="rh-k">' + k + '</div><div class="rh-v' + (cls || "") + '">' + v + '</div></div>'; }

  var GEAR = '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/></svg>';
  var REFRESH = '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-2.64-6.36L21 8"/><path d="M21 3v5h-5"/></svg>';
  var ARROW = '<svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M7 17 17 7M8 7h9v9"/></svg>';
  var DL = '<svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 15V3"/><path d="m7 10 5 5 5-5"/><path d="M5 21h14"/></svg>';
  var LEFT = '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>';
  var MIN = '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M6 12h12"/></svg>';
  var CLOSE = '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M17 7 7 17M7 7l10 10"/></svg>';

  // The colour the glass shows. A real element, not ::before: the glass
  // pictures the page from its elements.
  var backdrop = document.createElement("div");
  backdrop.id = "relayBg";
  backdrop.innerHTML = "<i></i><i></i><i></i><i></i>";
  document.body.appendChild(backdrop);
  var shell = document.createElement("div");
  shell.id = "relayShell";
  document.body.appendChild(shell);
  function glassUp() {
    if (typeof window.relayGlass === "function") try { window.relayGlass(shell); } catch (e) {}
  }
  var home = null;
  var page = "home";
  var err = "";
  var signing = false;
  // the login page's link while a login waits for its browser, and whether
  // 取消 ended it (its request then fails, and that is no failure to show)
  var loginURL = "";
  var cancelled = false;
  var copied = false;
  var just = "";
  var justId = "";
  var linePick = "cn";
  var upd = (window.relayFixture && window.relayFixture.update) || null;

  function esc(s) {
    return String(s == null ? "" : s).replace(/[&<>"']/g, function (c) {
      return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c];
    });
  }
  function iconURL(icon) {
    icon = icon || "";
    if (icon.indexOf(".") >= 0) return "icons/" + icon;
    if (icon === "zcode") return "icons/zcode.png";
    if (icon === "grok" || icon === "xai") return "icons/grok.svg";
    return "icons/" + icon + ".svg";
  }
  // The harness names a new account 默认组织. That is the default, as is an
  // empty name or the word default. A name the user chose is shown as it is.
  function orgName(raw) {
    var s = String(raw == null ? "" : raw).replace(/^\s+|\s+$/g, "");
    if (!s || s.toLowerCase() === "default" || s === "默认组织" || s === "預設組織") return say("orgDefault");
    return s;
  }
  function orgLine(s) {
    if (!s || !s.loggedIn) return "";
    var place = s.line === "global" ? say("global") : say("china");
    return place + " · " + orgName(s.org);
  }

  // region · org, then the currency and balance as its own span so a narrow
  // window can ellipsize the org and still show the amount. The tooltip is
  // the same words, so it does not show the server's default name.
  function accountHTML(s) {
    var line = orgLine(s);
    var bal = s && s.balance ? ((s.currency || "USD") + " " + s.balance) : "";
    var tip = esc(line + (bal ? "  " + bal : ""));
    return '<span class="rh-orgtext" title="' + tip + '">' + esc(line) + '</span>' + (bal ? '<span class="rh-baltext" title="' + tip + '">' + esc(bal) + '</span>' : "");
  }

  function header(logged) {
    var tools = logged
      ? '<div class="rh-tools"><button class="rh-hbtn" id="rhRefresh" type="button" title="' + esc(say("refresh")) + '">' + REFRESH + '<span class="rh-hlabel">' + say("refresh") + '</span></button>'
        + '<button class="rh-hbtn" id="rhGear" type="button" title="' + esc(say("settings")) + '">' + GEAR + '<span class="rh-hlabel">' + say("settings") + '</span></button></div>'
      : "";
    return '<header class="rh-top"><img class="rh-mark" src="icons/x6-app.png" alt="" width="28" height="28">'
      + '<div class="rh-id"><span class="rh-word">Relay Launcher</span><span class="rh-ver">' + esc(shortVer((home && home.version) || "")) + '</span></div>'
      + tools + caps() + '</header>';
  }

  // v0.1.24-relay reads v0.1.24 in the header; Settings shows it whole.
  function shortVer(v) { return String(v).replace(/-relay$/, ""); }

  // 60.78465 is drawn 60.78 with 465 quieter: cents are what people read.
  function money(raw) {
    var m = /^(-?[\d,]*)(?:\.(\d{0,2})(\d*))?$/.exec(String(raw == null ? "" : raw));
    if (!raw || !m) return esc(raw || "—");
    return esc(m[1] || "0") + (m[2] != null ? "." + esc(m[2]) : "") + (m[3] ? '<span class="rh-dec">' + esc(m[3]) + '</span>' : "");
  }

  // caps are the window's minimise and close. Close calls Window.Close,
  // which hides to the tray; Quit is the tray menu. Minimise goes to the
  // taskbar. Win+Down and the taskbar button use the window's own
  // WS_MINIMIZEBOX, which the main window keeps.
  function caps() {
    return '<div class="rh-win">'
      + '<button type="button" class="rh-cap" data-cap="min" title="' + esc(say("minimize")) + '" aria-label="' + esc(say("minimize")) + '">' + MIN + '</button>'
      + '<button type="button" class="rh-cap rh-cap-close" data-cap="close" title="' + esc(say("close")) + '" aria-label="' + esc(say("close")) + '">' + CLOSE + '</button>'
      + '</div>';
  }

  var winRT = window.relayFixture ? Promise.resolve(null) : import("/wails/runtime.js").catch(function () { return null; });
  function windowCap(kind) {
    if (window.relayFixture) { window.relayCap = kind; return; }
    winRT.then(function (w) {
      if (!w || !w.Window) return;
      if (kind === "min") w.Window.Minimise();
      else if (kind === "close") w.Window.Close();
    });
  }

  // A raw HTTP status ("501 Not Implemented") is not a sentence for the
  // account header. The screen keeps the last good account line.
  function polite(msg) {
    msg = String(msg || "");
    if (/^\d{3}\b/.test(msg) || /not implemented/i.test(msg)) return "";
    return msg;
  }

  // busy (the login still loading its model list behind the answer): a
  // connect that needs them waits disabled, then pullSession draws it on.
  function row(c, busy) {
    var meta = "", metaKind = "", kind = "", label = "", act = "";
    if (!c.installed) {
      kind = "quiet"; label = DL + say("download"); act = "dl";
    } else if (c.unsupported) {
      meta = say("unsupported");
    } else if (c.drift) {
      meta = say("changed"); metaKind = " warn";
      kind = "secondary"; label = say("again"); act = "reapply";
    } else if (!c.wired) {
      kind = "primary"; label = say("connect"); act = "connect";
    } else {
      kind = "secondary"; label = say("open"); act = "open";
    }
    if (c.id === justId && c.wired && !c.drift) { meta = say("justNow"); metaKind = " ok"; }
    else if (!meta && c.installed && c.version) meta = versionMeta(c);
    var btn = "";
    if (label) {
      if (act === "dl") btn = '<a class="rh-go quiet" href="' + esc(c.download) + '" data-dl="' + esc(c.download) + '">' + label + '</a>';
      else {
        // waiting on the login's model list: the button says so and drops
        // the yellow glass, since a disabled button that still looks live
        // read as broken (Chatwoot #736)
        var wait = busy && (act === "connect" || act === "reapply");
        btn = '<button class="rh-go ' + (wait ? "secondary wait" : kind) + '" type="button" data-act="' + act + '" data-id="' + esc(c.id) + '"'
          + (wait ? ' disabled aria-busy="true"' : "") + '>' + (wait ? say("loading") : label) + '</button>';
      }
    }
    return '<div class="rh-row' + (c.id === justId ? " rh-new" : "") + '">'
      + '<div class="rh-logo' + (/^(grok|xai|opencode|kimi|qoder|hermes|pi)$/.test(c.icon || "") ? " mono" : "") + '" style="background-image:url(\'' + esc(iconURL(c.icon)) + '\')"></div>'
      + '<span class="rh-name" title="' + esc(c.name) + '">' + esc(c.name) + '</span>'
      + kindTag(c)
      + (meta ? '<span class="rh-meta' + metaKind + '">' + esc(meta) + '</span>' : "")
      + '<span class="rh-fill"></span>' + btn + '</div>';
  }

  // CLI or desktop app, from the card's kind: two cards can share a name
  // (Codex), and a CLI-only card says so before it is opened.
  function kindTag(c) {
    // Installed, a card that is a CLI and a desktop app on one config
    // (OpenCode) says which of them is here: CLI, Desktop, or both.
    if (c.installed && variants[c.variant]) return '<span class="rh-kind" data-kind="' + c.variant + '">' + esc(say(variants[c.variant])) + '</span>';
    // One config read by both the CLI and the desktop app.
    if (c.shared) return '<span class="rh-kind" data-kind="shared">' + esc(say("sharedTag")) + '</span>';
    if (c.kind !== "cli" && c.kind !== "app") return "";
    return '<span class="rh-kind" data-kind="' + c.kind + '">' + esc(say(c.kind === "app" ? "appTag" : "cliTag")) + '</span>';
  }

  var variants = { cli: "variantCli", app: "variantApp", both: "variantBoth" };

  // The version beside the name: with both a CLI and a desktop app here,
  // each one's, labelled, so a CLI 1.x is never read as the app's 2.x.
  function versionMeta(c) {
    if (c.variant === "both" && c.cliVersion && c.appVersion) {
      return say("verCli").replace("{v}", c.cliVersion) + " · " + say("verApp").replace("{v}", c.appVersion);
    }
    if (c.variant === "both" && c.appVersion && !c.cliVersion) return say("verApp").replace("{v}", c.appVersion);
    if (c.variant === "both" && c.cliVersion) return say("verCli").replace("{v}", c.cliVersion);
    return c.version;
  }

  // Apps are grouped by what they need next: open, connect, or download.
  function group(title, list, busy) {
    if (!list.length) return "";
    return '<div class="rh-group-apps"><div class="rh-sec"><b>' + title + '</b><span>' + list.length + '</span></div>'
      + '<div class="rh-list">' + list.map(function (c) { return row(c, busy); }).join("") + '</div></div>';
  }

  // The app's own update (relayupdate): a line under the balance while a
  // new version is offered, downloading or installing.
  function updPct(u) { return u && u.total > 0 ? Math.min(100, Math.floor(u.done * 100 / u.total)) : 0; }
  function updLine(u) {
    if (!u || !u.supported) return "";
    var v = "v" + esc(u.latest || "");
    if (u.state === "available") return '<div class="rh-upd" role="status"><span>' + say("updAvail").replace("{v}", v) + '</span><button class="rh-go secondary" id="rhUpd" type="button">' + say("updGo") + '</button></div>';
    if (u.state === "downloading") return '<div class="rh-upd" role="status"><span>' + say("updDl").replace("{p}", updPct(u)) + '</span><i class="rh-updbar"><b style="width:' + updPct(u) + '%"></b></i></div>';
    if (u.state === "installing") return '<div class="rh-upd" role="status"><span>' + say("updInst") + '</span></div>';
    if (u.state === "error" && u.latest && u.latest !== u.current) return '<div class="rh-upd" role="alert"><span>' + say("updFail") + '</span><button class="rh-go secondary" id="rhUpd" type="button">' + say("updRetry") + '</button></div>';
    return "";
  }
  function updKey(u) { u = u || {}; return [u.state, u.latest, updPct(u), u.error].join("\n"); }
  function pullUpdate() {
    if (window.relayFixture || !home) return;
    api("relay/update").then(function (u) {
      if (updKey(u) === updKey(upd)) return;
      upd = u;
      draw();
    }).catch(function () {});
  }
  function startUpdate() {
    if (window.relayFixture) return;
    api("relay/update/install", {}).then(function (u) { upd = u; draw(); }).catch(function () {});
  }
  function checkUpdate() {
    if (window.relayFixture) return;
    upd = Object.assign({}, upd || {}, { state: "checking" });
    draw();
    api("relay/update/check", {}).then(function (u) { upd = u; draw(); }).catch(function () {});
  }

  function draw() {
    shell.hidden = false;
    if (!home) { shell.innerHTML = header(false); return; }
    if (page === "settings") return drawSettings();
    var s = home.session || {};
    var logged = !!s.loggedIn;
    var busy = !!s.busy;
    var top = header(logged);
    if (!logged) {
      // a login out in the browser: this page's own, or one the session
      // says is waiting (a page reloaded meanwhile)
      var waiting = signing || !!s.waiting;
      var url = s.loginURL || loginURL;
      var fail = err ? '<p class="rh-live" role="alert"><b>' + say("loginFail") + '</b> ' + say("loginWhy") + '</p>' : "";
      shell.innerHTML = top + '<div class="rh-body rh-center"><div class="rh-card-login">'
        + '<img class="rh-bigmark" src="icons/x6-app.png" alt="" width="48" height="48">'
        + '<h1>' + say("loginTitle") + '</h1><p>' + say("loginLead") + '</p>' + fail
        + '<div class="rh-field">' + say("line") + '</div><div class="rh-seg" id="rhLine">'
        + seg("cn", say("china")) + seg("global", say("global")) + seg("auto", say("auto"))
        + '</div><button class="rh-go primary' + (waiting ? " wait" : "") + '" id="rhLogin" type="button"' + (waiting ? " disabled" : "") + '>'
        + (waiting ? say("loginWait") : (err ? say("retry") : say("login"))) + '</button>' + waitRow(url) + '</div></div>';
      wire();
      glassUp();
      return;
    }
    var cards = home.cards || [];
    var on = cards.filter(function (c) { return c.installed && c.wired; });
    var off = cards.filter(function (c) { return c.installed && !c.wired; });
    var missing = cards.filter(function (c) { return !c.installed; });
    var live = polite(err) ? '<div class="rh-live" role="alert">' + esc(polite(err)) + '</div>' : "";
    // a model list that failed behind the login leaves Connect with nothing
    // to write; the session says why, so the screen does too
    var lost = !busy && !s.needsLogin && s.error && !polite(err) ? '<div class="rh-live" role="alert">' + esc(say("modelsFail")) + '</div>' : "";
    var again = s.needsLogin ? '<div class="rh-live" role="alert">' + esc(say("relogin")) + ' <button class="rh-go secondary" id="rhRelogin" type="button">' + say("login") + '</button></div>' : "";
    var banner = just ? '<div class="rh-sr" role="status">' + esc(just) + '</div>' : "";
    shell.innerHTML = top + '<div class="rh-body">'
      + '<section class="rh-account"><div style="min-width:0">'
      + '<div class="rh-num" title="' + esc(say("balance")) + '"><span class="rh-cur">' + esc(s.currency || "USD") + '</span>' + money(s.balance) + '</div>'
      + '<div class="rh-acct"><span class="rh-orgtext">' + esc(orgLine(s)) + '</span></div></div>'
      + '<a class="rh-pay" id="rhTopup" href="' + esc(home.console || "https://console.x6.ai") + '">' + say("pay") + ARROW + '</a></section>'
      + updLine(upd) + live + lost + again + banner
      + (cards.length ? '<section class="rh-panel rh-sheet">' + group(say("groupOn"), on, busy) + group(say("groupOff"), off, busy) + group(say("groupMissing"), missing, busy) + '</section>'
        + '<p class="rh-hint">' + esc(say("reopenHint")) + '</p>' : "")
      + '</div>';
    wire();
    glassUp();
  }

  // 浏览器没打开？ with 重新打开 · 复制链接 · 取消, under a login that waits
  function waitRow(url) {
    if (!(signing || (home.session && home.session.waiting))) return "";
    return '<div class="rh-waitrow" id="rhWait"><span class="rh-waittext">' + say("notOpen") + '</span><span class="rh-waitbtns">'
      + '<button class="rh-go quiet" id="rhReopen" type="button">' + say("reopen") + '</button>'
      + '<button class="rh-go quiet" id="rhCopy" type="button"' + (url ? "" : " disabled") + '>' + (copied ? say("copied") : say("copyLink")) + '</button>'
      + '<button class="rh-go quiet" id="rhCancel" type="button">' + say("cancel") + '</button></span></div>';
  }

  function seg(value, label) {
    var on = linePick === value ? " on" : "";
    return '<label class="' + on + '"><input type="radio" name="rhline" value="' + value + '"' + (on ? " checked" : "") + '>' + label + '</label>';
  }

  function drawSettings() {
    var s = home.session || {};
    var langs = [["system", say("follow")], ["zh", "简体中文"], ["zh-TW", "繁體中文"], ["en", "English"]];
    var cur = (window.bootPrefs && bootPrefs.lang) || "system";
    var account = s.loggedIn
      ? kv(say("org"), esc(orgName(s.org)), " rh-acct") + kv(say("line"), s.line === "global" ? say("global") : say("china"))
        + kv("", '<button class="rh-out" id="rhOut" type="button">' + say("logout") + '</button>')
      : kv(say("account"), esc(say("off")), " rh-acct");
    shell.innerHTML = '<header class="rh-top"><button class="rh-back" id="rhBack" type="button">' + LEFT + say("settings") + '</button>'
      + '<div class="rh-id"><span class="rh-word">Relay Launcher</span></div>'
      + caps() + '</header>'
      + '<div class="rh-body"><div class="rh-set"><h1>' + say("settings") + '</h1>'
      + '<section class="rh-panel rh-sheet"><div class="rh-group"><h2>' + say("account") + '</h2>' + account + '</div>'
      + '<div class="rh-group"><h2>' + say("language") + '</h2>'
      + kv(say("uiLang"), '<div class="rh-seg" id="rhLang">'
      + langs.map(function (pair) {
          var on = cur === pair[0] ? " on" : "";
          var extra = pair[0] === "zh" ? ' lang="zh-CN"' : (pair[0] === "zh-TW" ? ' lang="zh-TW"' : "");
          return '<label class="' + on + '"' + extra + '><input type="radio" name="rhlang" value="' + pair[0] + '"' + (on ? " checked" : "") + '>' + pair[1] + '</label>';
        }).join("") + '</div>')
      + '<div class="rh-credit">' + say("langNote") + '</div></div>'
      + '<div class="rh-group"><h2>' + say("version") + '</h2>'
      + kv(say("program"), esc(home.version || "")) + kv(say("rules"), esc(home.rulesRevision || ""))
      + '<div class="rh-credit">' + say("rulesNote") + '</div></div>'
      + quitSettings() + updSettings() + '</section>'
      + '<div class="rh-foot"><div class="rh-credit">Built on magpie (MIT), © yetone.</div><div class="rh-credit">Capability rules include ZCode (Apache-2.0), © Z.ai.</div></div>'
      + '</div></div>';
    wire();
    glassUp();
  }

  function quitSettings() {
    var on = home.restoreOnQuit !== false;
    return '<div class="rh-group"><h2>' + say("quitLabel") + '</h2>'
      + kv(say("quitRestore"), '<div class="rh-seg" id="rhQuit">'
      + [[true, say("quitOn")], [false, say("quitOff")]].map(function (pair) {
          var sel = pair[0] === on ? " on" : "";
          return '<label class="' + sel + '"><input type="radio" name="rhquit" value="' + (pair[0] ? "1" : "0") + '"' + (sel ? " checked" : "") + '>' + pair[1] + '</label>';
        }).join("") + '</div>')
      + '<div class="rh-credit">' + say("quitNote") + '</div></div>';
  }

  function updSettings() {
    var u = upd || {};
    if (u.supported === false) return "";
    var st = u.state === "checking" ? say("updChecking")
      : u.state === "available" ? say("updNew").replace("{v}", "v" + esc(u.latest || ""))
      : u.state === "downloading" ? say("updDl").replace("{p}", updPct(u))
      : u.state === "installing" ? say("updInst")
      : u.state === "error" ? say("updFail")
      : u.state === "latest" ? say("updLatest") : "";
    var btn = u.state === "available" || (u.state === "error" && u.latest && u.latest !== u.current)
      ? '<button class="rh-go secondary" id="rhUpd" type="button">' + say("updGo") + '</button>'
      : '<button class="rh-go quiet" id="rhUpdCheck" type="button"' + (u.state === "checking" || u.state === "downloading" || u.state === "installing" ? " disabled" : "") + '>' + say("updCheck") + '</button>';
    return '<div class="rh-group"><h2>' + say("updLabel") + '</h2>'
      + '<div class="rh-block"><div class="rh-k">' + esc(st) + '</div><div class="rh-v">' + btn + '</div></div>'
      + '<div class="rh-credit">' + say("updNote") + '</div></div>';
  }

  function cardBy(id) {
    return (home.cards || []).filter(function (c) { return c.id === id; })[0];
  }

  function wire() {
    var updBtn = document.getElementById("rhUpd");
    if (updBtn) updBtn.onclick = function () { updBtn.disabled = true; startUpdate(); };
    var updCheck = document.getElementById("rhUpdCheck");
    if (updCheck) updCheck.onclick = checkUpdate;
    ["rhTopup", "rhPayCard"].forEach(function (id) {
      var el = document.getElementById(id);
      if (el) el.onclick = function (e) { e.preventDefault(); openURL(el.getAttribute("href")); };
    });
    shell.querySelectorAll("[data-dl]").forEach(function (a) {
      a.onclick = function (e) { e.preventDefault(); openURL(a.getAttribute("data-dl")); };
    });
    var refresh = document.getElementById("rhRefresh");
    if (refresh) refresh.onclick = function () {
      refresh.disabled = true;
      refresh.setAttribute("aria-busy", "true");
      err = say("updating");
      call("relay/refresh", {}).then(function (r) {
        if (r && r.error && r.saved) err = say("modelsKept");
        else err = "";
        return call("relay/rules", {});
      }).then(function (r) {
        if (r && r.kept) err = say("rulesKept");
        return refreshHome();
      }).catch(function () {});
    };
    var gear = document.getElementById("rhGear");
    if (gear) gear.onclick = function () { page = "settings"; draw(); };
    var back = document.getElementById("rhBack");
    if (back) back.onclick = function () { page = "home"; err = ""; draw(); };
    var login = document.getElementById("rhLogin");
    if (login) login.onclick = function () { startLogin(); };
    var reopen = document.getElementById("rhReopen");
    if (reopen) reopen.onclick = function () { reopenLogin(); };
    var copy = document.getElementById("rhCopy");
    if (copy) copy.onclick = function () { copyLogin(); };
    var cancel = document.getElementById("rhCancel");
    if (cancel) cancel.onclick = function () { cancelLogin(); };
    var relog = document.getElementById("rhRelogin");
    if (relog) relog.onclick = function () { startLogin(); };
    shell.querySelectorAll('#rhLine input').forEach(function (input) {
      input.onchange = function () { linePick = input.value; draw(); };
    });
    shell.querySelectorAll('#rhQuit input').forEach(function (input) {
      input.onchange = function () {
        home.restoreOnQuit = input.value === "1";
        draw();
        call("relay/restore-on-quit", { on: home.restoreOnQuit }).then(function (h) { if (h && h.cards) home = h; draw(); });
      };
    });
    shell.querySelectorAll('#rhLang input').forEach(function (input) {
      input.onchange = function () {
        if (window.bootPrefs) bootPrefs.lang = input.value;
        if (typeof savePrefs === "function") savePrefs({ lang: input.value });
        if (typeof setLocale === "function") setLocale(input.value);
        draw();
      };
    });
    var out = document.getElementById("rhOut");
    if (out) out.onclick = function () { call("x6/logout", {}).then(refreshHome); };
    shell.querySelectorAll("[data-cap]").forEach(function (b) {
      b.onclick = function (e) {
        e.preventDefault();
        e.stopPropagation();
        windowCap(b.getAttribute("data-cap"));
      };
    });
    shell.querySelectorAll("[data-act]").forEach(function (b) {
      b.onclick = function () { onAct(b.getAttribute("data-act"), b.getAttribute("data-id")); };
    });
  }

  function openURL(url) {
    if (window.relayFixture) { window.relayOpened = url; return; }
    if (typeof api === "function") api("open", { url: url }).catch(function () { location.href = url; });
    else location.href = url;
  }

  function call(path, body) {
    if (window.relayFixture) return Promise.resolve(home);
    return api(path, body).catch(function (e) { err = polite((e && e.message) || String(e)); draw(); throw e; });
  }

  function startLogin() {
    // one already out in the browser: its page again, not a second login
    if (signing || (home && home.session && home.session.waiting)) { reopenLogin(); return; }
    signing = true;
    cancelled = false;
    copied = false;
    loginURL = "";
    err = "";
    draw();
    if (window.relayFixture) { signing = false; return; }
    api("x6/login", { line: linePick, locale: document.documentElement.lang || "" }).then(function () {
      signing = false;
      loginURL = "";
      just = "";
      return refreshHome();
    }).catch(function (e) {
      signing = false;
      loginURL = "";
      err = cancelled ? "" : ((e && e.message) || say("loginFail"));
      cancelled = false;
      refreshHome();
    });
  }

  // 重新打开: the server opens the waiting login's page again and answers
  // at once; the login itself is still the first request's
  function reopenLogin() {
    if (window.relayFixture) { window.relayOpened = (home.session && home.session.loginURL) || loginURL; return; }
    api("x6/login", { line: linePick, locale: document.documentElement.lang || "" }).then(function (s) {
      if (s && s.loginURL) loginURL = s.loginURL;
    }).catch(function () {});
  }

  // 复制链接: through the host's clipboard first, as the other pages copy
  function copyLogin() {
    var url = (home.session && home.session.loginURL) || loginURL;
    if (!url) return;
    var done = function () { copied = true; draw(); setTimeout(function () { copied = false; draw(); }, 1600); };
    if (window.relayFixture) { window.relayCopied = url; done(); return; }
    api("copy", { text: url }).then(done).catch(function () {
      if (navigator.clipboard && navigator.clipboard.writeText) navigator.clipboard.writeText(url).then(done).catch(function () {});
    });
  }

  // 取消: the waiting login stops and 登录 can be pressed again
  function cancelLogin() {
    cancelled = true;
    if (window.relayFixture) {
      signing = false;
      if (home.session) { home.session.waiting = false; home.session.loginURL = ""; home.session.busy = false; }
      draw();
      return;
    }
    api("x6/login/cancel", {}).then(function (s) {
      signing = false;
      loginURL = "";
      err = "";
      if (s && home) home.session = s;
      draw();
    }).catch(function () {});
  }

  function sessionKey(s) {
    s = s || {};
    return [s.loggedIn, s.line, s.org, s.balance, s.currency, s.points, s.needsLogin, s.busy, s.error, s.waiting, s.loginURL].join("\n");
  }

  function refreshHome() {
    if (window.relayFixture) { draw(); return Promise.resolve(); }
    return Promise.all([
      api("relay/home"),
      api("x6/session").catch(function () { return null; }),
    ]).then(function (rs) {
      home = rs[0];
      home.session = rs[1];
      draw();
    }).catch(function (e) { err = polite((e && e.message) || String(e)); draw(); });
  }

  // The wallet poll lands after the first paint. Ask again so the saved
  // balance shows without a click, and a revoked session grows a re-login
  // hint without dropping the amount already on the line.
  // While a login waits it is asked too: the session carries the page
  // the browser was given, for 重新打开 and 复制链接.
  function pullSession() {
    if (window.relayFixture || !home) return;
    api("x6/session").then(function (s) {
      if (!s || sessionKey(s) === sessionKey(home.session)) return;
      if (s.loginURL) loginURL = s.loginURL;
      var was = home.session || {};
      home.session = s;
      // a login another request was waiting on finished (a page reloaded
      // while it waited): the cards come with the account
      if (!signing && s.loggedIn && !was.loggedIn) { refreshHome(); return; }
      draw();
    }).catch(function () {});
  }

  function onAct(act, id) {
    var c = cardBy(id);
    if (!c) return;
    if (act === "connect") {
      if (c.link) { openURL(c.link); return; }
      call("relay/connect", { id: id }).then(function () {
        just = (lang() === "en" ? c.name + say("just") : say("just") + c.name);
        justId = id;
        return refreshHome();
      });
      return;
    }
    if (act === "reapply") { call("relay/reapply", { id: id }).then(refreshHome); return; }
    if (act === "open") {
      if (window.relayFixture) return;
      // A CLI with no program here says which card and what to do, in the
      // window's language, not the server's sentence.
      api("relay/open", { id: id, link: c.kind === "app" && c.link && !c.wired ? c.link : "" }).catch(function (e) {
        var msg = (e && e.message) || String(e);
        err = /command not found/i.test(msg) ? say("noCommand").replace("{name}", c.name) : polite(msg);
        draw();
      });
      return;
    }
  }

  // The WebView2 child window receives the click, so the parent's
  // HTCAPTION never runs. While the button is down, ask the window to
  // start a caption drag. A double-click does not maximise.
  document.addEventListener("mousedown", function (e) {
    if (!document.body.classList.contains("window")) return;
    if (e.button !== 0 || e.detail > 1 || !e.target.closest || !e.target.closest("#relayShell .rh-top")) return;
    if (e.target.closest("button, a, input, label, .rh-tools, .rh-win")) return;
    if (window.chrome && chrome.webview && chrome.webview.postMessage) chrome.webview.postMessage("wails:drag");
  }, true);

  // The shell stays the page's paper colour until this runs. The window is
  // shown when navigation finishes, which is before the home request
  // returns, so the header has to be in the page already or the window is
  // blank. A request that never settles leaves the header up.
  if (!shell.querySelector(".rh-top")) shell.innerHTML = header(false);
  if (window.relayFixture) {
    home = window.relayFixture;
    if (window.relayPage) page = window.relayPage;
    window.relayShow = function (p) { page = p || "home"; draw(); };
    draw();
    return;
  }
  var homeStarted = false;
  function startHome() {
    if (homeStarted) return;
    homeStarted = true;
    refreshHome();
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", startHome);
  startHome();
  setInterval(pullSession, 2000);
  setInterval(pullUpdate, 1500);
})();
