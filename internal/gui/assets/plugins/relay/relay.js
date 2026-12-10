// Relay Launcher's page code, kept out of app.js so the core script budget
// still holds. index.html loads this before app.js. el, t and field are
// app.js globals, called only after that script has run.
var relay = {
  hides: ["sessions", "library", "artifacts", "routing", "groups", "gateway", "usage", "masking", "plugins"],
  on(draft, pr) { return (draft?.preset || pr?.id) === "x6-relay"; },
  // the empty Providers page: one tile, then the key field
  first(tiles, providers, f, tile) {
    const x6 = providers.presets.find((p) => p.id === "x6-relay");
    if (!(x6 && !f && !providers.providers.length)) return false;
    const kind = el("div", "kind");
    kind.append(el("b", "", t("Your relay")), el("span", "", t("one key, every model")));
    const grid = el("div", "grid");
    grid.append(tile(x6));
    const tip = el("div", "none");
    tip.append(t("Paste your API key below to connect Relay Launcher to your account."));
    tiles.append(kind, grid, tip);
    return true;
  },
  // shown with or without a saved key: Save posts the new value in its place
  key(ed, p, keyWrap) {
    ed.append(...field(t("API key"), keyWrap, t(p?.key?.set ? "Paste a new value for this key; its name, place and settings stay" : "Paste your relay API key. Models load automatically after saving.")));
  },
  // save is drawEditor's save(), hoisted above the return that calls this
  bar(bar, saveBtn, ed, key, save, isNew) {
    if (isNew) saveBtn.textContent = t("Save and load models");
    saveBtn.onclick = save;
    bar.append(el("span", "grow"), saveBtn);
    ed.append(bar);
    setTimeout(() => key.focus(), 0);
    return ed;
  },
};

// A customer build's boot.js sets product. The page then says that name
// wherever the word magpie is the product, and leaves paths, the program
// file and model ids (magpie/…) as they are. The credit line keeps magpie.
(function () {
  var name = window.bootPrefs && bootPrefs.product;
  if (name !== "Relay Launcher") return;
  // Before app.js paints: the Magpie window stays out of sight. The main
  // screen is #relayShell, drawn by relayhome.js.
  document.documentElement.classList.add("relay-on");
  // The main window shows #relayShell alone (relayhome.js); the upstream
  // pages behind it are never seen. app.js's load() and x6Sync() below stay
  // out of them here: reading /api/state and drawing the hidden Agents page
  // from a many-second answer was most of what blocked the page just as
  // login finished, until WebView2 reloaded it (HANDOVER.md, P0 login
  // freeze). The tray panel (body.panel) keeps both.
  window.relayHomeMain = document.body.classList.contains("window");
  // Windows zh-* (simplified or traditional) stays Chinese. Every other
  // system language is English. A saved zh, zh-TW or en still wins.
  if (typeof sysLocale === "function") {
    sysLocale = function (sys) {
      if (/^zh-(tw|hk|mo|hant)\b/.test(sys)) return "zh-TW";
      return sys.startsWith("zh") ? "zh" : "en";
    };
  }
  var cover = document.createElement("style");
  cover.textContent = "html.relay-on body>*:not(#relayShell):not(#rhMenu):not(#relayFail):not(script){display:none!important}html.relay-on #relayShell{display:flex!important}#relayFail[hidden]{display:none!important}";
  document.head.appendChild(cover);
  function say(s) {
    if (!s || !/magpie/i.test(s)) return s;
    if (s.indexOf("Built on magpie (MIT)") >= 0) return s;
    s = s.replace(/https?:\/\/usemagpie\.ai\S*/gi, "https://x6.ai");
    s = s.replace(/usemagpie\.ai/gi, "x6.ai");
    s = s.replace(/github\.com\/yetone\/magpie\S*/gi, "https://x6.ai");
    s = s.replace(/discord\.gg\/\S+/gi, "https://x6.ai");
    s = s.replace(/\.config\/magpie/gi, ".config/relay-launcher");
    s = s.replace(/magpie/gi, name);
    return s;
  }
  var painting = false;
  function paint(root) {
    if (painting || !root) return;
    painting = true;
    var walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {
      acceptNode: function (n) {
        var e = n.parentElement;
        if (!e || e.closest("script,style,textarea,[data-keep]")) return NodeFilter.FILTER_REJECT;
        return NodeFilter.FILTER_ACCEPT;
      },
    });
    var nodes = [];
    while (walker.nextNode()) nodes.push(walker.currentNode);
    for (var i = 0; i < nodes.length; i++) {
      var next = say(nodes[i].nodeValue);
      if (next !== nodes[i].nodeValue) nodes[i].nodeValue = next;
    }
    // tooltips and placeholders are attributes, so the text walk misses them
    var labeled = root.querySelectorAll("[title],[aria-label],[placeholder]");
    for (var j = 0; j < labeled.length; j++) {
      var el = labeled[j];
      if (el.closest("[data-keep]")) continue;
      ["title", "aria-label", "placeholder"].forEach(function (a) {
        var v = el.getAttribute(a);
        var n = say(v);
        if (n !== v) el.setAttribute(a, n);
      });
    }
    var about = document.getElementById("about");
    if (about && !about.querySelector("[data-relay-credit]")) {
      var row = document.createElement("div");
      row.className = "row pref";
      row.dataset.relayCredit = "1";
      row.innerHTML = '<div class="who"><div class="name">Relay Launcher</div><div class="sub" data-keep="1"></div></div>';
      about.prepend(row);
    }
    var credit = about && about.querySelector("[data-keep]");
    if (credit && typeof t === "function") {
      var line = t("Built on magpie (MIT), © yetone.");
      if (credit.textContent !== line) credit.textContent = line;
      var aboutBox = document.getElementById("about");
      if (aboutBox && !aboutBox.querySelector("[data-zcode-credit]")) {
        var z = document.createElement("div");
        z.className = "sub";
        z.dataset.zcodeCredit = "1";
        z.dataset.keep = "1";
        z.textContent = "Capability rules include ZCode (Apache-2.0), © Z.ai.";
        credit.parentElement.appendChild(z);
      }
    }
    try { if (!window.relayHomeMain) { x6Chrome(); x6Apply(); } } catch (e) {}
    document.querySelectorAll("#addSheet .row-head, #addSheet .find").forEach(function (n) { n.hidden = true; });
    document.querySelectorAll("button").forEach(function (b) {
      var label = (b.textContent || "").replace(/\s+/g, "");
      if (/^(＋|\+)?(Addprovider|添加供应商|Addaprovider|添加第一个供应商)$/i.test(label)) b.hidden = true;
    });
    if (window.bootPrefs && bootPrefs.noUpdates) {
      ["#update", ".update-pill-row", ".update-auto-row", ".update-every-row", ".update-channel-row", ".update-download-row", ".update-restart-row", "#updateSourceRow", "#updateProxyRow", ".whatsnew-row"].forEach(function (sel) {
        var nodes = document.querySelectorAll(sel);
        for (var i = 0; i < nodes.length; i++) nodes[i].hidden = true;
      });
      var aboutRows = document.querySelectorAll("#about .row");
      for (var r = 0; r < aboutRows.length; r++) {
        var name = aboutRows[r].querySelector(".name");
        var label = name ? name.textContent : "";
        var body = aboutRows[r].textContent || "";
        if (/update|mirror|download source|what's new|whats new|restart only/i.test(label) || /downloaded from|statusline|\/v1\/magpie\/|Website|Community|Discord|GitHub|Open-source licenses/i.test(body)) {
          aboutRows[r].hidden = true;
        }
      }
    }
    var icon = document.querySelector('link[rel="icon"]');
    if (icon) icon.setAttribute("href", "icons/x6-app.png");
    var brand = document.querySelector(".brand .logo");
    if (brand && !brand.querySelector("img")) {
      brand.innerHTML = '<img src="icons/x6-app.png" alt="" width="18" height="18" style="width:18px;height:18px;object-fit:contain"><span class="tail" hidden></span>';
    }
    var marks = document.querySelectorAll(".ic[data-icon='x6']");
    for (var m = 0; m < marks.length; m++) {
      if (marks[m].querySelector("img")) continue;
      marks[m].textContent = "";
      var img = document.createElement("img");
      img.src = "icons/x6-app.png";
      img.alt = "";
      img.draggable = false;
      img.width = 16;
      img.height = 16;
      img.style.cssText = "width:16px;height:16px;object-fit:contain";
      marks[m].append(img);
    }
    var restart = document.querySelectorAll("#about button");
    for (var b = 0; b < restart.length; b++) {
      if (/restart only/i.test(restart[b].textContent || "")) restart[b].hidden = true;
    }
    var away = document.querySelectorAll("a[href], .row, code");
    for (var k = 0; k < away.length; k++) {
      var href = away[k].getAttribute("href") || "";
      var blob = href + " " + (away[k].textContent || "");
      if (/usemagpie|yetone\/magpie|discord\.gg|\/magpie\//i.test(blob)) {
        var row = away[k].closest(".row") || away[k];
        row.hidden = true;
      }
    }
    var apple = document.querySelector('meta[name="apple-mobile-web-app-title"]');
    if (apple) apple.setAttribute("content", name);
    painting = false;
  }
  // The tray popover is its own page. It must follow the session, not a
  // providers list it read once before login finished.
  function x6Sync() {
    if (typeof api !== "function" || window.x6Syncing) return;
    window.x6Syncing = true;
    var main = !!window.relayHomeMain;
    // The main window never shows the providers page, and its full list
    // every second was weight it did not need (the tray panel still reads
    // both). Only the session is watched there, for x6Apply's account bits.
    var asks = [api("x6/session").catch(function () { return null; })];
    if (!main) asks.push(api("providers").catch(function () { return null; }));
    Promise.all(asks).then(function (rs) {
      var s = rs[0], p = rs[1];
      // A failed read is unknown. Only a session and a provider list that
      // both arrived can say logged out; either one saying yes is enough.
      var sOk = !!(s && typeof s.loggedIn === "boolean");
      var pOk = !!(p && Array.isArray(p.providers));
      if (!sOk && !pOk) return;
      var yes = (sOk && s.loggedIn) || (pOk && p.providers.length > 0);
      // the main window asks no providers list: its session alone answers
      // a session read that failed says nothing, and must not take the saved
      // key down with it
      var no = sOk && !s.loggedIn && !s.error && (main || (pOk && p.providers.length === 0));
      if (!yes && !no) return;
      var logged = yes;
      var was = window.x6Logged;
      window.x6Logged = logged;
      window.x6Session = s || null;
      if (logged) window.x6Empty = false;
      else if (list) window.x6Empty = true;
      var relayOn = document.documentElement.classList.contains("relay-on");
      // The key is already saved when login returns. The Agents page still
      // holds the list it read before that, and would say there is nothing
      // to connect until the next read. Read it now, before any page shows;
      // the main window has no Agents page to correct (relayhome.js draws
      // its own cards from /api/relay/home).
      var fresh = Promise.resolve();
      if (!main && logged && was !== true && typeof api === "function") {
        fresh = api("state").then(function (st) {
          if (st && typeof state !== "undefined") {
            state = st;
            if (typeof renderAgents === "function") renderAgents();
          }
        }).catch(function () {});
      }
      fresh.then(function () {
        if (relayOn) return;
        if (logged && was !== true) {
          adding = false;
          editing = null;
          draft = null;
          if (typeof show === "function" && typeof view !== "undefined" && view === "providers") show("agents");
        } else if (!logged && was !== false && typeof show === "function" && typeof view !== "undefined" && view === "agents" && !window.x6KeyFallback) {
          show("providers");
        }
      });
      if (!relayOn) x6Apply();
    }).catch(function () {}).then(function () { window.x6Syncing = false; });
  }
  function x6Chrome() {
    document.querySelectorAll('#ptabs [data-ptab="routing"], #ptabs [data-ptab="usage"], #panelRouting').forEach(function (n) {
      if (n && !n.hidden) n.hidden = true;
    });
    if (document.body.classList.contains("panel")) {
      var prof = document.getElementById("profBtn");
      if (prof && !prof.hidden) prof.hidden = true;
    }
  }
  function x6Apply() {
    x6Chrome();
    var card = document.getElementById("x6login");
    if (window.x6Logged) {
      if (card) card.hidden = true;
      var sheet = document.getElementById("addSheet");
      if (sheet && !sheet.hidden) sheet.hidden = true;
      x6Guide(window.x6Session);
      x6AccountFrom(window.x6Session);
      return;
    }
    if (!window.x6KeyFallback) x6Card();
    x6Guide(null);
  }
  // 默认组织 is the name x6 gives an account that was never renamed.
  function x6Org(raw) {
    var s = String(raw == null ? "" : raw).replace(/^\s+|\s+$/g, "");
    var lang = (document.documentElement.lang || (window.bootPrefs && bootPrefs.lang) || "").toLowerCase().replace(/_/g, "-");
    var label = "Default organization";
    if (/^zh-(tw|hk|mo|hant)\b/.test(lang)) label = "預設組織";
    else if (lang.indexOf("zh") === 0) label = "默认组织";
    if (!s || s.toLowerCase() === "default" || s === "默认组织" || s === "預設組織") return label;
    return s;
  }
  function x6Guide(s) {
    document.querySelectorAll(".guide-step[data-step=routing], .ag-install-plugins, #view-agents .profiles, #view-agents > .profiles").forEach(function (n) { if (!n.hidden) n.hidden = true; });
    var step = document.querySelector(".guide-step[data-step=source]");
    if (!step) return;
    var title = step.querySelector(".guide-title");
    var say = step.querySelector(".guide-say");
    var go = step.querySelector(".guide-go");
    var tick = step.querySelector(".guide-tick");
    if (window.x6Logged) {
      step.classList.add("done");
      var who = "X6 · " + (s && s.line === "global" ? t("Global") : t("China"));
      if (s) who += " · " + x6Org(s.org);
      if (title && title.textContent !== who) title.textContent = who;
      if (title) title.title = who;
      var sub = "";
      if (s && s.balance) sub = (s.currency || "USD") + " " + s.balance;
      if (s && s.points) sub += (sub ? " · " : "") + t("{n} points", { n: s.points });
      var loginSay = t("One click opens the browser. Relay Launcher keeps the device key; you never paste it.");
      if (!sub && say && say.textContent && say.textContent !== loginSay && say.textContent !== t("Signed in")) sub = say.textContent;
      if (!sub) sub = t("Signed in");
      if (say && say.textContent !== sub) say.textContent = sub;
      var count = document.querySelector(".guide .guide-n");
      if (count) {
        var agentDone = !!document.querySelector(".guide-step.done:not([data-step=source])");
        var want = t("{n} of {m} done", { n: (agentDone ? 2 : 1), m: 2 });
        if (count.textContent !== want) count.textContent = want;
      }
      if (tick && tick.textContent && tick.textContent !== "✓") tick.textContent = "✓";
      if (go) go.hidden = true;
      return;
    }
    var stepTitle = t("Log in with X6");
    var stepSay = t("One click opens the browser. Relay Launcher keeps the device key; you never paste it.");
    if (title && title.textContent !== stepTitle) title.textContent = stepTitle;
    if (say && say.textContent !== stepSay) say.textContent = stepSay;
    if (go && !go.dataset.x6) {
      go.dataset.x6 = "1";
      go.textContent = stepTitle;
      go.onclick = function (e) { e.stopPropagation(); if (typeof show === "function") show("providers"); };
    }
  }
  function x6Card() {
    var host = document.getElementById("view-providers");
    if (!host || typeof el !== "function") return;
    var card = document.getElementById("x6login");
    if (window.x6Logged || window.x6KeyFallback) {
      if (card) card.hidden = true;
      return;
    }
    if (editing && editing.preset === "x6-relay" && !window.x6KeyFallback) {
      adding = false;
      editing = null;
      draft = null;
    }
    var sheet = document.getElementById("addSheet");
    if (sheet && !sheet.hidden) sheet.hidden = true;
    if (!card) {
      card = el("div", "editor roomy");
      card.id = "x6login";
      card.style.margin = "28px auto";
      card.style.maxWidth = "440px";
      var h = el("div", "ehead");
      h.append(el("b", "", t("Log in with X6")));
      card.append(h);
      card.append(el("div", "hint", t("One click opens the browser. Relay Launcher keeps the device key; you never paste it.")));
      var line = el("select");
      line.id = "x6line";
      [["cn", t("China")], ["global", t("Global")], ["auto", t("Auto, whichever answers faster")]].forEach(function (o) {
        var op = el("option", "", o[1]);
        op.value = o[0];
        line.append(op);
      });
      line.value = "cn";
      line.style.margin = "12px 0";
      card.append(line);
      var go = el("button", "text primary", t("Log in with X6"));
      go.type = "button";
      var msg = el("div", "hint");
      go.onclick = function () {
        go.disabled = true;
        msg.textContent = t("Opening the browser to sign in…");
        api("x6/login", { line: line.value, locale: document.documentElement.lang || "" }).then(function () {
          window.x6KeyFallback = false;
          return loadProvidersNow();
        }).then(function () {
          card.hidden = true;
          x6Sync();
        }).catch(function (e) {
          msg.textContent = (e && e.message) || String(e);
          go.disabled = false;
        });
      };
      var alt = el("button", "text", t("Use an API key instead"));
      alt.type = "button";
      alt.onclick = function () {
        window.x6KeyFallback = true;
        card.hidden = true;
        adding = false;
        if (typeof reEdit === "function") reEdit({ preset: "x6-relay" });
      };
      var bar = el("div", "bar");
      bar.append(go, alt);
      card.append(msg, bar);
      host.prepend(card);
    }
    if (card.hidden) card.hidden = false;
  }
  function x6AccountFrom(s) {
      var host = document.getElementById("view-providers");
      if (!host) return;
      var bar = document.getElementById("x6account");
      if (!s || !s.loggedIn) { if (bar) bar.hidden = true; return; }
      var bits = ["X6", s.line === "global" ? t("Global") : t("China"), x6Org(s.org)];
      if (s.balance) bits.push((s.currency || "USD") + " " + s.balance);
      if (s.points) bits.push(t("{n} points", { n: s.points }));
      var label = bits.join(" · ") + (s.needsLogin ? " !" : "");
      if (bar && bar.dataset.label === label && !bar.hidden) return;
      if (!bar) {
        bar = el("div", "row pref");
        bar.id = "x6account";
        host.prepend(bar);
      }
      bar.dataset.label = label;
      if (bar.hidden) bar.hidden = false;
      bar.replaceChildren();
      var who = el("div", "who");
      var name = el("div", "name", bits.join(" · "));
      name.title = bits.join(" · ");
      who.append(name);
      if (s.needsLogin) who.append(el("div", "sub", t("Sign in again to refresh the balance.")));
      var out = el("button", "text", t("Log out"));
      out.type = "button";
      out.onclick = function () {
        api("x6/logout", {}).then(function () { return loadProvidersNow(); }).then(function () { x6Sync(); });
      };
      bar.append(who, out);
  }
  paint(document.body);
  new MutationObserver(function () { paint(document.body); }).observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ["title", "aria-label", "placeholder"] });
  // The popover stays open across login. Ask again while it is showing,
  // and as soon as it is opened or focused.
  var x6Timer = setInterval(function () { try { x6Chrome(); x6Sync(); } catch (e) {} }, 1000);
  document.addEventListener("visibilitychange", function () { if (!document.hidden) x6Sync(); });
  window.addEventListener("focus", function () { x6Sync(); });
  x6Sync();
})();
