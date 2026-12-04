// Relay Launcher's main screen: one card per agent. Loaded for every
// build and does nothing unless this page is Relay Launcher.
(function () {
  var on = window.relayFixture || (window.bootPrefs && bootPrefs.product === "Relay Launcher");
  if (!on) return;
  var css = document.createElement("link");
  css.rel = "stylesheet";
  css.href = "relayhome.css";
  document.head.appendChild(css);
  document.documentElement.classList.add("relay-on");

  function zh() {
    var lang = (document.documentElement.lang || (window.bootPrefs && bootPrefs.lang) || "zh");
    return String(lang).toLowerCase().indexOf("zh") === 0;
  }
  function say(a, b) { return zh() ? a : b; }

  var shell = document.createElement("div");
  shell.id = "relayShell";
  document.body.appendChild(shell);
  var home = null;
  var page = "home";
  var err = "";

  function esc(s) {
    return String(s == null ? "" : s).replace(/[&<>"']/g, function (c) {
      return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c];
    });
  }

  function draw() {
    if (!home) {
      shell.innerHTML = '<div class="rh-top"><div class="rh-brand">Relay Launcher</div></div>';
      return;
    }
    if (page === "settings") return drawSettings();
    var who = home.session && home.session.loggedIn ? (home.session.org || "X6") : "";
    var top = ''
      + '<header class="rh-top">'
      + '<div class="rh-brand"><img src="icons/x6.png" alt=""><span>Relay Launcher</span><span class="rh-ver">' + esc(home.version || "") + '</span></div>'
      + '<div class="rh-grow"></div>'
      + (home.session && home.session.balance ? '<span class="rh-ver">' + esc(((home.session.currency || "") + " " + home.session.balance).trim()) + '</span>' : '')
      + '<button class="rh-link" id="rhRefresh" type="button">' + say("更新模型", "Refresh models") + '</button>'
      + '<button class="rh-link" id="rhRules" type="button" title="' + esc((home.rulesRevision || "") + " " + (home.rulesSource || "")) + '">' + say("更新规则", "Refresh rules") + '</button>'
      + '<a class="rh-link" id="rhTopup" href="' + esc(home.console || "https://console.x6.ai") + '">' + say("充值", "Top up") + '</a>'
      + '<button class="rh-gear" id="rhGear" type="button">' + say("设置", "Settings") + '</button>'
      + (who ? '<button class="rh-avatar" id="rhWho" type="button" title="' + esc(who) + '">' + esc(who.slice(0, 1)) + '</button>'
        : '<button class="rh-link" id="rhLogin" type="button">' + say("登录", "Log in") + '</button>')
      + '</header>';
    if (err) top += '<div class="rh-err">' + esc(err) + '</div>';
    var cards = (home.cards || []).map(function (c) {
      var sub;
      if (!c.installed) {
        sub = say("未安装，请先下载", "Not installed. Download it first.") + ' · <a href="' + esc(c.download) + '" data-dl="' + esc(c.download) + '">' + say("下载", "Download") + '</a>';
      } else {
        sub = c.version ? esc(c.version) : say("已安装", "Installed");
      }
      var now = "";
      if (c.wired && c.modelLabel) now = '<div class="rh-now">' + say("当前接入：", "Connected: ") + esc(c.modelLabel) + '</div>';
      if (c.drift) now += '<div class="rh-now">' + esc(c.driftDetail || say("另一工具改过这份配置。重新接入会写回 X6。", "Another tool changed this config. Connect again to write X6 back.")) + '</div>';
      var btn = "";
      if (!c.installed) {
        btn = '<a class="rh-go" href="' + esc(c.download) + '" data-dl="' + esc(c.download) + '">' + say("下载", "Download") + '</a>';
      } else if (c.drift) {
        btn = '<button class="rh-go warn" type="button" data-act="reapply" data-id="' + esc(c.id) + '">' + say("重新接入", "Connect again") + '</button>';
      } else if (!c.wired) {
        btn = '<button class="rh-go" type="button" data-act="connect" data-id="' + esc(c.id) + '">' + say("连接 X6", "Connect X6") + '</button>';
      } else {
        btn = '<button class="rh-go open" type="button" data-act="open" data-id="' + esc(c.id) + '">' + (c.kind === "cli" ? say("打开终端", "Open terminal") : say("打开应用", "Open app")) + '</button>';
        if (c.restore || (c.models && c.models.length) || (c.efforts && c.efforts.length)) {
          btn += '<button class="rh-more" type="button" data-act="menu" data-id="' + esc(c.id) + '" aria-label="' + say("更多", "More") + '">▾</button>';
        }
      }
      return '<article class="rh-card" data-card="' + esc(c.id) + '">'
        + '<div class="rh-ico" style="background-image:url(\'icons/' + esc(c.icon) + (c.icon.indexOf(".") < 0 ? ".svg" : "") + '\')"></div>'
        + '<div><div class="rh-name">' + esc(c.name) + '</div><div class="rh-sub">' + sub + '</div>' + now + '</div>'
        + '<div class="rh-acts">' + btn + '</div></article>';
    }).join("");
    shell.innerHTML = top + '<div class="rh-list">' + cards + '</div>';
    wire();
  }

  function drawSettings() {
    var s = home.session || {};
    var account = s.loggedIn
      ? esc([s.org, s.balance && ((s.currency || "") + " " + s.balance)].filter(Boolean).join(" · ") || "X6")
      : say("未登录", "Not signed in");
    shell.innerHTML = ''
      + '<header class="rh-top"><button class="rh-back" id="rhBack" type="button">' + say("返回", "Back") + '</button><div class="rh-brand">Relay Launcher</div></header>'
      + '<div class="rh-set"><h2>' + say("设置", "Settings") + '</h2>'
      + '<div class="rh-row"><div class="k">' + say("账户", "Account") + '</div><div class="v">' + account + '</div>'
      + (s.loggedIn ? '<button class="rh-link" id="rhOut" type="button" style="margin-top:8px">' + say("退出登录", "Log out") + '</button>' : '<button class="rh-link" id="rhLogin" type="button" style="margin-top:8px">' + say("登录", "Log in") + '</button>')
      + '</div>'
      + '<div class="rh-row"><div class="k">' + say("网关", "Gateway") + '</div><div class="v">' + esc(home.gateway || "") + '</div><div class="rh-note">' + say("各应用通过这个地址接入。端口在高级设置里改。", "Agents use this address. The port is in advanced settings.") + '</div></div>'
      + '<div class="rh-row"><div class="k">' + say("规则", "Rules") + '</div><div class="v">' + esc(home.rulesRevision || say("内置", "Bundled")) + (home.rulesSource ? " · " + esc(home.rulesSource) : "") + '</div><button class="rh-link" id="rhRules" type="button" style="margin-top:8px">' + say("更新规则", "Refresh rules") + '</button><div class="rh-note">' + say("签名校验通过后立即生效，不用重装。", "Applied as soon as the signature checks, without reinstalling.") + '</div></div>'
      + '<div class="rh-row"><div class="k">' + say("充值", "Top up") + '</div><div class="v"><a class="rh-link" id="rhTopup" href="' + esc(home.console) + '">' + say("打开 X6 控制台", "Open the X6 console") + '</a></div></div>'
      + '<div class="rh-row"><button class="rh-go" id="rhAdv" type="button">' + say("高级设置", "Advanced settings") + '</button><div class="rh-note" style="margin-top:8px">' + say("模型列表、日志和网关端口。", "Model list, logs and the gateway port.") + '</div></div>'
      + '</div>';
    wire();
  }

  function cardBy(id) {
    return (home.cards || []).filter(function (c) { return c.id === id; })[0];
  }

  function wire() {
    var topup = document.getElementById("rhTopup");
    if (topup) topup.onclick = function (e) { e.preventDefault(); openURL(topup.getAttribute("href")); };
    shell.querySelectorAll("[data-dl]").forEach(function (a) {
      a.onclick = function (e) { e.preventDefault(); openURL(a.getAttribute("data-dl")); };
    });
    var refresh = document.getElementById("rhRefresh");
    if (refresh) refresh.onclick = function () {
      refresh.disabled = true;
      call("relay/refresh", {}).then(function (r) {
        if (r && r.banner) home.banner = r.banner;
        if (r && r.error && r.saved) err = say("仍使用上次的模型列表。", "Still using the last model list.") + " " + r.error;
        return refreshHome();
      }).catch(function () {});
    };
    var rules = document.getElementById("rhRules");
    if (rules) rules.onclick = function () {
      rules.disabled = true;
      call("relay/rules", {}).then(function (r) {
        if (r && r.kept) err = say("仍使用上一份规则。", "Still using the last rules.") + (r.error ? " " + r.error : "");
        else if (r && r.revision) err = "";
        return refreshHome();
      }).catch(function () {});
    };
    var gear = document.getElementById("rhGear");
    if (gear) gear.onclick = function () { page = "settings"; draw(); };
    var back = document.getElementById("rhBack");
    if (back) back.onclick = function () { page = "home"; shell.hidden = false; draw(); };
    var login = document.getElementById("rhLogin");
    if (login) login.onclick = function () { if (typeof show === "function") { shell.hidden = true; show("providers"); } };
    var out = document.getElementById("rhOut");
    if (out) out.onclick = function () { call("x6/logout", {}).then(refreshHome); };
    var adv = document.getElementById("rhAdv");
    if (adv) adv.onclick = function () {
      shell.hidden = true;
      if (typeof show === "function") show("settings");
      if (!document.getElementById("rhFloat")) {
        var b = document.createElement("button");
        b.id = "rhFloat";
        b.className = "rh-back";
        b.type = "button";
        b.textContent = say("返回", "Back");
        b.style.cssText = "position:fixed;z-index:90;top:12px;left:12px";
        b.onclick = function () { b.remove(); shell.hidden = false; page = "home"; draw(); };
        document.body.appendChild(b);
      }
    };
    shell.querySelectorAll("[data-act]").forEach(function (b) {
      b.onclick = function (e) { onAct(b.getAttribute("data-act"), b.getAttribute("data-id"), e.currentTarget); };
    });
  }

  function openURL(url) {
    if (window.relayFixture) { window.relayOpened = url; return; }
    if (typeof api === "function") api("open", { url: url }).catch(function () { location.href = url; });
    else location.href = url;
  }

  function call(path, body) {
    err = "";
    if (window.relayFixture) return Promise.resolve(home);
    return api(path, body).catch(function (e) { err = (e && e.message) || String(e); draw(); throw e; });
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
    }).catch(function (e) { err = (e && e.message) || String(e); draw(); });
  }

  function onAct(act, id, el) {
    var c = cardBy(id);
    if (!c) return;
    if (act === "connect") {
      if (c.link) { openURL(c.link); return; }
      call("relay/connect", { id: id }).then(function (h) { if (h && h.cards) { home = h; home.session = (home.session); } return refreshHome(); });
      return;
    }
    if (act === "reapply") { call("relay/reapply", { id: id }).then(refreshHome); return; }
    if (act === "open") { call("relay/open", { id: id, link: c.kind === "app" && c.link && !c.wired ? c.link : "" }); return; }
    if (act === "menu") openMenu(c, el);
  }

  function openMenu(c, anchor) {
    var old = document.getElementById("rhMenu");
    if (old) old.remove();
    var menu = document.createElement("div");
    menu.id = "rhMenu";
    menu.className = "rh-menu";
    var html = "";
    if (c.models && c.models.length) {
      html += '<div class="rh-note" style="padding:6px 10px">' + say("切换模型", "Switch model") + '</div>';
      c.models.slice(0, 40).forEach(function (m) {
        html += '<button type="button" data-pick="model" data-value="' + esc(m.value) + '">' + esc(m.label) + '</button>';
      });
    }
    if (c.efforts && c.efforts.length) {
      html += '<div class="rh-note" style="padding:6px 10px">' + say("思考强度", "Thinking effort") + '</div>';
      c.efforts.forEach(function (m) {
        html += '<button type="button" data-pick="effort" data-value="' + esc(m.value) + '">' + esc(m.label) + '</button>';
      });
    }
    if (c.fast != null) {
      html += '<label class="rh-fast">' + say("快速模式", "Fast mode") + '<input type="checkbox" data-fast="1"' + (c.fast ? " checked" : "") + '></label>';
    }
    if (c.restore) html += '<button type="button" data-pick="off">' + say("断开连接", "Disconnect") + '</button>';
    menu.innerHTML = html;
    document.body.appendChild(menu);
    var r = anchor.getBoundingClientRect();
    menu.style.top = (r.bottom + 6) + "px";
    menu.style.left = Math.max(8, r.right - 240) + "px";
    menu.querySelectorAll("[data-pick]").forEach(function (b) {
      b.onclick = function () {
        var pick = b.getAttribute("data-pick");
        menu.remove();
        if (pick === "off") call("relay/disconnect", { id: c.id }).then(refreshHome);
        else call("relay/pick", { id: c.id, field: pick, value: b.getAttribute("data-value") }).then(refreshHome);
      };
    });
    var fast = menu.querySelector("[data-fast]");
    if (fast) fast.onchange = function () {
      menu.remove();
      call("relay/fast", { on: fast.checked }).then(refreshHome);
    };
    setTimeout(function () {
      document.addEventListener("mousedown", function close(e) {
        if (!menu.contains(e.target)) { menu.remove(); document.removeEventListener("mousedown", close); }
      });
    }, 0);
  }

  if (window.relayFixture) {
    home = window.relayFixture;
    if (window.relayPage) page = window.relayPage;
    draw();
    return;
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", refreshHome);
  else refreshHome();
})();
