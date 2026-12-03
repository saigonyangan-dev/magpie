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
    if (!s || s.indexOf("magpie") < 0) return s;
    return s.replace(/(^|[^A-Za-z0-9_./\\])magpie(?![A-Za-z0-9_./])/g, function (_, p) { return p + name; });
  }
  var painting = false;
  function paint(root) {
    if (painting || !root) return;
    painting = true;
    var walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {
      acceptNode: function (n) {
        var e = n.parentElement;
        if (!e || e.closest("script,style,code,textarea,[data-keep]")) return NodeFilter.FILTER_REJECT;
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
      row.innerHTML = '<div class="who"><div class="name">Relay Launcher</div><div class="sub" data-keep="1">Built on magpie (MIT), © yetone.</div></div>';
      about.prepend(row);
    }
    if (window.bootPrefs && bootPrefs.noUpdates) {
      ["#update", ".update-pill-row", ".update-auto-row", ".update-every-row", ".update-channel-row", ".update-download-row", ".update-restart-row", "#updateSourceRow", ".whatsnew-row"].forEach(function (sel) {
        var nodes = document.querySelectorAll(sel);
        for (var i = 0; i < nodes.length; i++) nodes[i].hidden = true;
      });
    }
    var icon = document.querySelector('link[rel="icon"]');
    if (icon) icon.setAttribute("href", "icons/relay.svg");
    var apple = document.querySelector('meta[name="apple-mobile-web-app-title"]');
    if (apple) apple.setAttribute("content", name);
    painting = false;
  }
  paint(document.body);
  new MutationObserver(function () { paint(document.body); }).observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ["title", "aria-label", "placeholder"] });
})();
