// Fails when a relay-only build still shows the word magpie somewhere other
// than the About credit "Built on magpie (MIT)".
//
// UI and locale prose is judged the way the page rewrites it (relay.js).
// A string with no space is an identifier and may keep the word. Installer
// text, the version resource and a built binary are grepped as a person
// would read them: prose that still says magpie, other than the credit,
// fails. Pass a built exe as the first argument to include it.
import { readFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";

const credit = "Built on magpie (MIT)";
// fileURLToPath, not URL.pathname: pathname keeps %20 and the /C: form,
// so a checkout under a folder with spaces was unreadable
const root = fileURLToPath(new URL("..", import.meta.url));
const hits = [];

function note(where, text) {
  hits.push(where + ": " + text.replace(/\s+/g, " ").slice(0, 180));
}

function say(s) {
  if (!s || !/magpie/i.test(s)) return s;
    if (s.includes(credit) || s.includes("基于 magpie（MIT）")) return s;
  if (/usemagpie|yetone\/magpie|discord\.gg|\/magpie\//i.test(s)) return s;
  s = s.replace(/\.config\/magpie/gi, ".config/relay-launcher");
  s = s.replace(/magpie/gi, "Relay Launcher");
  return s;
}

function prose(s) {
  return /magpie/i.test(s) && /\s/.test(s);
}

function stringsOf(file) {
  const t = readFileSync(root + file, "utf8");
  const out = [];
  const re = /"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|`(?:\\.|[^`\\])*`/g;
  let m;
  while ((m = re.exec(t))) out.push(m[0].slice(1, -1));
  return out;
}

const hidden = /usemagpie|yetone\/magpie|discord\.gg|\/magpie\//i;

for (const file of ["internal/gui/assets/i18n.js", "internal/gui/assets/index.html"]) {
  for (const s of stringsOf(file)) {
    if (!prose(s) || hidden.test(s)) continue;
    const next = say(s);
    if (/magpie/i.test(next) && !next.includes(credit) && !next.includes("基于 magpie（MIT）")) note(file, s);
  }
}

const relay = readFileSync(root + "internal/gui/assets/plugins/relay/relay.js", "utf8");
for (const need of ["usemagpie", "yetone", "discord", "/magpie/"]) {
  if (!relay.includes(need)) note("relay.js hide", "missing hide for " + need);
}

function rawFile(file) {
  const t = readFileSync(root + file, "utf8");
  for (const line of t.split("\n")) {
    if (!/magpie/i.test(line)) continue;
    if (line.includes(credit) || line.toLowerCase().includes("built on magpie (mit)")) continue;
    if (line.includes("基于 magpie（MIT）") || line.includes("基於 magpie（MIT）")) continue;
    if (line.trim().startsWith(";") || line.trim().startsWith("#") || line.trim().startsWith("//")) continue;
    // the uninstaller names the old registration only to delete it
    if (/Uninstall\\magpie|App Paths\\magpie\.exe|Magpie\.lnk/.test(line) && /Delete|ReadRegStr/.test(line)) continue;
    note(file, line.trim());
  }
}
rawFile("build/windows/relay-launcher.nsi");
rawFile("build/windows/winres-relay.json");
rawFile("build/windows/package-relay.sh");

function scanBinary(path) {
  const b = readFileSync(path);
  const needle = Buffer.from("magpie");
  const seen = new Set();
  let from = 0;
  let shown = 0;
  while (from < b.length) {
    const at = b.indexOf(needle, from);
    if (at < 0) break;
    from = at + needle.length;
    const window = b.subarray(Math.max(0, at - 80), Math.min(b.length, at + 80));
    let s = "";
    for (const c of window) s += c >= 32 && c < 127 ? String.fromCharCode(c) : "\n";
    for (const part of s.split("\n")) {
      if (!prose(part) || part.includes(credit) || hidden.test(part)) continue;
      if (/github\.com\/yetone\/magpie|\/\/|\/\*|json:|struct |func\(/.test(part)) continue;
      const next = say(part);
      if (!/magpie/i.test(next) || next.includes(credit)) continue;
      const line = part.replace(/\s+/g, " ").slice(0, 160);
      if (seen.has(line)) continue;
      seen.add(line);
      if (shown < 40) note(path, line);
      shown++;
    }
  }
  console.log("binary prose still saying magpie: " + seen.size);
}

function scanCLI(bin) {
  const home = "/tmp/relay-cli-check-home";
  const cmds = [["--help"], ["help"], ["version"], ["provider", "--help"], ["agent", "--help"], ["settings", "--help"]];
  for (const args of cmds) {
    const r = spawnSync(bin, args, { encoding: "utf8", timeout: 20000, env: { ...process.env, HOME: home, XDG_CONFIG_HOME: home + "/.config" } });
    const text = (r.stdout || "") + (r.stderr || "");
    if (/magpie/i.test(text) && !text.includes(credit) && !text.includes("基于 magpie（MIT）")) {
      note(bin + " " + args.join(" "), text.replace(/\s+/g, " ").slice(0, 180));
    }
  }
}

if (process.argv[2]) {
  scanBinary(process.argv[2]);
  scanCLI(process.argv[2]);
}

if (hits.length) {
  console.log("user-visible magpie, other than the About credit:");
  for (const h of hits) console.log("  " + h);
  console.log(hits.length + " hit(s)");
  process.exit(1);
}
console.log("relay visible check: no user-visible magpie outside the About credit");
if (process.argv[2]) console.log("binary: " + process.argv[2]);
