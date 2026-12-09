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

  var TEXT = {
    en: {
      refresh: "Refresh", pay: "Recharge", settings: "Settings", back: "Back",
      login: "Log in", retry: "Try again", line: "Route", china: "China", global: "Global", auto: "Auto",
      connected: "Connected", off: "Not connected", changed: "Config changed elsewhere",
      missing: "Not installed", installed: "Installed", unsupported: "Not supported yet",
      open: "Open", connect: "Connect", again: "Connect again", download: "Download",
      balance: "Balance", account: "Account", version: "Version", rules: "Rules", language: "Language",
      follow: "Follow Windows", logout: "Log out",
      loginLead: "After you log in, installed apps appear here. One click connects them.",
      loginFail: "Sign-in did not finish.",
      loginWhy: "The browser was closed, or X6 did not return an account. The route you picked is unchanged.",
      rulesNote: "A verified signature applies at once. No reinstall.",
      langNote: "Chinese Windows (zh-*) uses Chinese. Every other language uses English.",
      updating: "Updating…", rulesKept: "Still using the last rules.", modelsKept: "Still using the last model list.",
      just: " connected",
      minimize: "Minimize", close: "Close",
      relogin: "Sign in again to refresh the balance.",
      orgDefault: "Default organization"
    },
    zh: {
      refresh: "更新", pay: "充值", settings: "设置", back: "返回",
      login: "登录", retry: "再试一次", line: "线路", china: "中国", global: "全球", auto: "自动",
      connected: "已连接", off: "未连接", changed: "配置在别处被改过",
      missing: "未安装", installed: "已安装", unsupported: "暂不支持接入",
      open: "打开", connect: "连接", again: "重新接入", download: "下载",
      balance: "余额", account: "账户", version: "版本", rules: "规则", language: "语言",
      follow: "跟随 Windows", logout: "退出登录",
      loginLead: "登录后，已安装的应用会显示在这里。点一下即可接入。",
      loginFail: "登录没有完成。",
      loginWhy: "浏览器被关掉了，或 X6 没有返回账户。选中的线路还在。",
      rulesNote: "签名校验通过后立即生效，不用重装。",
      langNote: "中文系统（zh-*）显示中文，其他语言显示英文。",
      updating: "正在更新…", rulesKept: "仍使用上一份规则。", modelsKept: "仍使用上次的模型列表。",
      just: "已接入 ",
      minimize: "最小化", close: "关闭",
      relogin: "请重新登录以刷新余额。",
      orgDefault: "默认组织"
    },
    "zh-TW": {
      refresh: "更新", pay: "充值", settings: "設定", back: "返回",
      login: "登入", retry: "再試一次", line: "線路", china: "中國", global: "全球", auto: "自動",
      connected: "已連線", off: "未連線", changed: "設定在別處被改過",
      missing: "未安裝", installed: "已安裝", unsupported: "暫不支援接入",
      open: "打開", connect: "連線", again: "重新接入", download: "下載",
      balance: "餘額", account: "帳戶", version: "版本", rules: "規則", language: "語言",
      follow: "跟隨 Windows", logout: "登出",
      loginLead: "登入後，已安裝的應用會顯示在這裡。點一下即可接入。",
      loginFail: "登入沒有完成。",
      loginWhy: "瀏覽器被關掉了，或 X6 沒有返回帳戶。選中的線路還在。",
      rulesNote: "簽名驗證通過後立即生效，不用重裝。",
      langNote: "中文系統（zh-*）顯示中文，其他語言顯示英文。",
      updating: "正在更新…", rulesKept: "仍使用上一份規則。", modelsKept: "仍使用上次的模型清單。",
      just: "已接入 ",
      minimize: "最小化", close: "關閉",
      relogin: "請重新登入以刷新餘額。",
      orgDefault: "預設組織"
    }
  };

  function lang() {
    var raw = (document.documentElement.lang || (window.bootPrefs && bootPrefs.lang) || "zh").toLowerCase().replace(/_/g, "-");
    if (/^zh-(tw|hk|mo|hant)\b/.test(raw)) return "zh-TW";
    if (raw.indexOf("zh") === 0) return "zh";
    return "en";
  }
  function say(key) { return (TEXT[lang()] || TEXT.en)[key]; }

  var GEAR = '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/></svg>';
  var REFRESH = '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M20 12a8 8 0 1 1-2.2-5.5"/><path d="M20 4v5h-5"/></svg>';
  var PLUS = '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="8"/><path d="M12 8v8M8 12h8"/></svg>';

  var shell = document.createElement("div");
  shell.id = "relayShell";
  document.body.appendChild(shell);
  var home = null;
  var page = "home";
  var err = "";
  var signing = false;
  var just = "";
  var linePick = "cn";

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
    var pay = logged
      ? '<a class="rh-hbtn rh-pay" id="rhTopup" href="' + esc((home && home.console) || "https://console.x6.ai") + '">' + PLUS + '<span class="rh-hlabel">' + say("pay") + '</span></a>'
      : "";
    var tools = logged
      ? '<div class="rh-tools"><button class="rh-hbtn" id="rhRefresh" type="button" title="' + esc(say("refresh")) + '">' + REFRESH + '<span class="rh-hlabel">' + say("refresh") + '</span></button>' + pay
        + '<button class="rh-hbtn" id="rhGear" type="button" title="' + esc(say("settings")) + '">' + GEAR + '<span class="rh-hlabel">' + say("settings") + '</span></button></div>'
      : "";
    return '<header class="rh-top"><img class="rh-mark" src="icons/x6-app.png" alt="" width="28" height="28">'
      + '<div class="rh-id"><span class="rh-word">Relay Launcher</span><span class="rh-ver">' + esc((home && home.version) || "") + '</span></div>'
      + tools + caps() + '</header>';
  }

  // caps are the window's minimise and close. Close calls Window.Close,
  // which hides to the tray; Quit is the tray menu. Minimise goes to the
  // taskbar. Win+Down and the taskbar button use the window's own
  // WS_MINIMIZEBOX, which the main window keeps.
  function caps() {
    return '<div class="rh-win">'
      + '<button type="button" class="rh-cap" data-cap="min" title="' + esc(say("minimize")) + '" aria-label="' + esc(say("minimize")) + '">&#xE921;</button>'
      + '<button type="button" class="rh-cap rh-cap-close" data-cap="close" title="' + esc(say("close")) + '" aria-label="' + esc(say("close")) + '">&#xE8BB;</button>'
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
    var status, kind = "", label = "", act = "";
    if (!c.installed) {
      status = say("missing");
      kind = "quiet"; label = say("download"); act = "dl";
    } else if (c.unsupported) {
      status = say("unsupported");
    } else if (c.drift) {
      status = say("changed");
      kind = "secondary"; label = say("again"); act = "reapply";
    } else if (!c.wired) {
      status = say("off");
      kind = "primary"; label = say("connect"); act = "connect";
    } else {
      status = say("connected");
      kind = "secondary"; label = say("open"); act = "open";
    }
    var dot = c.wired && !c.drift ? "on" : (c.drift ? "warn" : "");
    var ver = c.installed && c.version ? '<span class="rh-ver">' + esc(c.version) + '</span>' : "";
    var btn = "";
    if (label) {
      if (act === "dl") btn = '<a class="rh-go quiet" href="' + esc(c.download) + '" data-dl="' + esc(c.download) + '">' + label + '</a>';
      else btn = '<button class="rh-go ' + kind + '" type="button" data-act="' + act + '" data-id="' + esc(c.id) + '"'
        + (busy && (act === "connect" || act === "reapply") ? " disabled" : "") + '>' + label + '</button>';
    }
    return '<div class="rh-card' + (c.installed ? "" : " miss") + '">'
      + '<div class="rh-logo" style="background-image:url(\'' + esc(iconURL(c.icon)) + '\')"></div>'
      + '<div><div class="rh-name">' + esc(c.name) + ver + '</div>'
      + '<div class="rh-st"><i class="rh-dot ' + dot + '"></i>' + esc(status) + '</div></div>'
      + btn + '</div>';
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
      var fail = err ? '<p class="rh-live" role="alert"><b>' + say("loginFail") + '</b> ' + say("loginWhy") + '</p>' : "";
      shell.innerHTML = top + '<div class="rh-login"><p>' + say("loginLead") + '</p>' + fail
        + '<div class="rh-field">' + say("line") + '</div><div class="rh-seg" id="rhLine">'
        + seg("cn", say("china")) + seg("global", say("global")) + seg("auto", say("auto"))
        + '</div><div style="margin-top:16px"><button class="rh-go primary" id="rhLogin" type="button">'
        + (err ? say("retry") : say("login")) + '</button></div></div>';
      wire();
      return;
    }
    var cards = home.cards || [];
    var installed = cards.filter(function (c) { return c.installed; });
    var missing = cards.filter(function (c) { return !c.installed; });
    var live = polite(err) ? '<div class="rh-live" role="alert">' + esc(polite(err)) + '</div>' : "";
    var again = s.needsLogin ? '<div class="rh-live" role="alert">' + esc(say("relogin")) + ' <button class="rh-go secondary" id="rhRelogin" type="button">' + say("login") + '</button></div>' : "";
    var banner = just ? '<div class="rh-banner">' + esc(just) + '</div>' : "";
    var narrow = '<div class="rh-acctline">' + accountHTML(s) + '</div>'
      + '<div class="rh-body rh-rows">' + live + again + banner + cards.map(function (c) { return row(c, busy); }).join("") + '</div>';
    var wide = '<div class="rh-wide">' + live + again + banner
      + '<section class="rh-account"><div><div class="rh-org">' + accountHTML(s) + '</div><div class="rh-route">' + say("line") + ' ' + (s.line === "global" ? say("global") : say("china")) + '</div></div>'
      + '<div class="rh-bal"><div class="rh-k">' + say("balance") + '</div><div class="rh-num">' + esc(s.balance || "—") + '<span>' + esc(s.currency || "USD") + '</span></div>'
      + '<a class="rh-go primary" id="rhPayCard" href="' + esc(home.console || "https://console.x6.ai") + '">' + say("pay") + '</a></div></section>'
      + '<div class="rh-sec">' + say("installed") + '</div><div class="rh-grid">' + installed.map(function (c) { return row(c, busy); }).join("") + '</div>'
      + (missing.length ? '<div class="rh-sec">' + say("missing") + '</div><div class="rh-missing">' + missing.map(function (c) {
          return '<div class="rh-chip"><div class="rh-logo" style="background-image:url(\'' + esc(iconURL(c.icon)) + '\')"></div><span>' + esc(c.name) + '</span>'
            + '<a class="rh-go quiet" data-dl="' + esc(c.download) + '" href="' + esc(c.download) + '">' + say("download") + '</a></div>';
        }).join("") + '</div>' : "")
      + '</div>';
    shell.innerHTML = top + narrow + wide;
    wire();
  }

  function seg(value, label) {
    var on = linePick === value ? " on" : "";
    return '<label class="' + on + '"><input type="radio" name="rhline" value="' + value + '"' + (on ? " checked" : "") + '>' + label + '</label>';
  }

  function drawSettings() {
    var s = home.session || {};
    var langs = [["system", say("follow")], ["zh", "简体中文"], ["zh-TW", "繁體中文"], ["en", "English"]];
    var cur = (window.bootPrefs && bootPrefs.lang) || "system";
    shell.innerHTML = '<header class="rh-top"><button class="rh-back" id="rhBack" type="button">' + say("back") + '</button>'
      + '<div class="rh-id"><span class="rh-word">Relay Launcher</span><span class="rh-ver">' + esc(home.version || "") + '</span></div>'
      + caps() + '</header>'
      + '<div class="rh-set"><h1>' + say("settings") + '</h1>'
      + '<div class="rh-block"><div class="rh-k">' + say("version") + '</div><div class="rh-v">' + esc(home.version || "") + '</div></div>'
      + '<div class="rh-block"><div class="rh-k">' + say("rules") + '</div><div class="rh-v">' + esc(home.rulesRevision || "") + '</div><div class="rh-credit">' + say("rulesNote") + '</div></div>'
      + '<div class="rh-block"><div class="rh-k">' + say("line") + '</div><div class="rh-v">' + (s.line === "global" ? say("global") : say("china")) + '</div></div>'
      + '<div class="rh-block"><div class="rh-k">' + say("language") + '</div><div class="rh-seg" id="rhLang">'
      + langs.map(function (pair) {
          var on = cur === pair[0] ? " on" : "";
          var extra = pair[0] === "zh" ? ' lang="zh-CN"' : (pair[0] === "zh-TW" ? ' lang="zh-TW"' : "");
          return '<label class="' + on + '"' + extra + '><input type="radio" name="rhlang" value="' + pair[0] + '"' + (on ? " checked" : "") + '>' + pair[1] + '</label>';
        }).join("")
      + '</div><div class="rh-credit">' + say("langNote") + '</div></div>'
      + '<div class="rh-block"><div class="rh-k">' + say("account") + '</div><div class="rh-v rh-acct">' + (s.loggedIn ? accountHTML(s) : esc(say("off"))) + '</div>'
      + (s.loggedIn ? '<button class="rh-go secondary" id="rhOut" type="button" style="margin-top:8px">' + say("logout") + '</button>' : '')
      + '</div>'
      + '<div class="rh-block"><div class="rh-credit">Built on magpie (MIT), © yetone.</div><div class="rh-credit">Capability rules include ZCode (Apache-2.0), © Z.ai.</div></div>'
      + '</div>';
    wire();
  }

  function cardBy(id) {
    return (home.cards || []).filter(function (c) { return c.id === id; })[0];
  }

  function wire() {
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
    var relog = document.getElementById("rhRelogin");
    if (relog) relog.onclick = function () { startLogin(); };
    shell.querySelectorAll('#rhLine input').forEach(function (input) {
      input.onchange = function () { linePick = input.value; draw(); };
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
    if (signing) return;
    signing = true;
    err = "";
    draw();
    if (window.relayFixture) { signing = false; return; }
    api("x6/login", { line: linePick, locale: document.documentElement.lang || "" }).then(function () {
      signing = false;
      just = "";
      return refreshHome();
    }).catch(function (e) {
      signing = false;
      err = (e && e.message) || say("loginFail");
      draw();
    });
  }

  function sessionKey(s) {
    s = s || {};
    return [s.loggedIn, s.line, s.org, s.balance, s.currency, s.points, s.needsLogin, s.busy].join("\n");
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
  function pullSession() {
    if (window.relayFixture || !home || signing) return;
    api("x6/session").then(function (s) {
      if (!s || sessionKey(s) === sessionKey(home.session)) return;
      home.session = s;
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
        return refreshHome();
      });
      return;
    }
    if (act === "reapply") { call("relay/reapply", { id: id }).then(refreshHome); return; }
    if (act === "open") { call("relay/open", { id: id, link: c.kind === "app" && c.link && !c.wired ? c.link : "" }); return; }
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
})();
