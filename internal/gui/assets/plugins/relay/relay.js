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
    }
    try { x6Card(); x6Boot(); x6Agents(); } catch (e) {}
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
    if (icon) icon.setAttribute("href", "icons/x6.png");
    var brand = document.querySelector(".brand .logo");
    if (brand && !brand.querySelector("img")) {
      brand.innerHTML = '<img src="icons/x6.png" alt="" width="18" height="18" style="width:18px;height:18px;border-radius:4px"><span class="tail" hidden></span>';
    }
    var marks = document.querySelectorAll(".ic[data-icon='x6']");
    for (var m = 0; m < marks.length; m++) {
      if (marks[m].querySelector("img")) continue;
      marks[m].textContent = "";
      var img = document.createElement("img");
      img.src = "icons/x6.png";
      img.alt = "";
      img.draggable = false;
      img.width = 16;
      img.height = 16;
      img.style.cssText = "width:16px;height:16px;border-radius:3px";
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
  function x6Boot() {
    // The list is not loaded until Providers is shown, so an empty install
    // would otherwise stay on Agents. Read it once and open Providers when
    // there is no account yet. An account already there leaves Agents up.
    if (window.x6Booted || window.x6Booting) return;
    if (typeof api !== "function" || typeof show !== "function") return;
    window.x6Booting = true;
    api("providers").then(function (p) {
      window.x6Booted = true;
      var list = p && Array.isArray(p.providers) ? p.providers : [];
      window.x6Empty = !list.length;
      if (window.x6Empty && view === "agents") show("providers");
    }).catch(function () { window.x6Booting = false; });
  }
  function x6Agents() {
    if (window.x6Empty && providers && Array.isArray(providers.providers) && providers.providers.length && !window.x6WentAgents) {
      window.x6Empty = false;
      window.x6WentAgents = true;
      adding = false;
      editing = null;
      draft = null;
      if (typeof show === "function") show("agents");
    }
    document.querySelectorAll(".guide-step[data-step=routing], .ag-install-plugins, #view-agents .profiles, #view-agents > .profiles").forEach(function (n) { if (!n.hidden) n.hidden = true; });
    var stepTitle = t("Log in with X6");
    var stepSay = t("One click opens the browser. Relay Launcher keeps the device key; you never paste it.");
    var step = document.querySelector(".guide-step[data-step=source] .guide-title");
    if (step && step.textContent !== stepTitle) step.textContent = stepTitle;
    var say1 = document.querySelector(".guide-step[data-step=source]:not(.done) .guide-say");
    if (say1 && say1.textContent !== stepSay) say1.textContent = stepSay;
    var go = document.querySelector(".guide-step[data-step=source] .guide-go");
    if (go && !go.dataset.x6) {
      go.dataset.x6 = "1";
      go.textContent = stepTitle;
      go.onclick = function (e) { e.stopPropagation(); if (typeof show === "function") show("providers"); };
    }
  }
  function x6Card() {
    var host = document.getElementById("view-providers");
    if (!host || typeof el !== "function") return;
    var logged = providers && Array.isArray(providers.providers) && providers.providers.length;
    var card = document.getElementById("x6login");
    if (logged || window.x6KeyFallback) {
      if (card) card.hidden = true;
      x6Account();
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
          if (typeof show === "function") show("agents");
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
  var x6Shown = 0;
  function x6Account() {
    var now = Date.now();
    if (now - x6Shown < 15000 && document.getElementById("x6account")) return;
    x6Shown = now;
    api("x6/session").then(function (s) {
      var host = document.getElementById("view-providers");
      if (!host) return;
      var bar = document.getElementById("x6account");
      if (!s || !s.loggedIn) { if (bar) bar.hidden = true; return; }
      if (!bar) {
        bar = el("div", "row pref");
        bar.id = "x6account";
        host.prepend(bar);
      }
      bar.hidden = false;
      var bits = ["X6", s.line === "global" ? t("Global") : t("China")];
      if (s.org) bits.push(s.org);
      if (s.balance) bits.push((s.currency || "USD") + " " + s.balance);
      if (s.points) bits.push(t("{n} points", { n: s.points }));
      bar.replaceChildren();
      var who = el("div", "who");
      who.append(el("div", "name", bits.join(" · ")));
      if (s.needsLogin) who.append(el("div", "sub", t("Sign in again to refresh the balance.")));
      var out = el("button", "text", t("Log out"));
      out.type = "button";
      out.onclick = function () {
        api("x6/logout", {}).then(function () { return loadProvidersNow(); }).then(function () { x6Shown = 0; x6Card(); });
      };
      bar.append(who, out);
    }).catch(function () {});
  }
  paint(document.body);
  new MutationObserver(function () { paint(document.body); }).observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ["title", "aria-label", "placeholder"] });
  // api() arrives with app.js, after this file. Ask once it is there.
  var x6Timer = setInterval(function () {
    try { x6Boot(); } catch (e) {}
    if (window.x6Booted) clearInterval(x6Timer);
  }, 200);
})();
