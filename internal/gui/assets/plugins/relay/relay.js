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
