// Browser check for the guide: opens pages over file:// in headless Chrome, reports
// console errors / exceptions / failed loads, and can take screenshots and run JS.
// Dev tool only (run with Bun, no packages):
//
//   bun tools/browser/check.js [--dark] [--reduced] [--print] [--width 1400] [--height 900]
//        [--shot DIR] [--full] [--eval "js expression"] page.html [page2.html ...]
//
// Exit code 1 if any page logged an error.
import { spawn } from "node:child_process";
import { mkdtempSync, writeFileSync, mkdirSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve, basename } from "node:path";

const CHROME = process.env.CHROME || "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";
const args = process.argv.slice(2);
const opt = { dark: false, reduced: false, print: false, width: 1400, height: 900, shot: null, full: false, evals: [], pages: [] };
for (let i = 0; i < args.length; i++) {
  const a = args[i];
  if (a === "--dark") opt.dark = true;
  else if (a === "--reduced") opt.reduced = true;
  else if (a === "--print") opt.print = true;
  else if (a === "--full") opt.full = true;
  else if (a === "--width") opt.width = Number(args[++i]);
  else if (a === "--height") opt.height = Number(args[++i]);
  else if (a === "--shot") opt.shot = args[++i];
  else if (a === "--eval") opt.evals.push(args[++i]);
  else opt.pages.push(a);
}
if (!opt.pages.length) { console.error("usage: check.js [options] page.html ..."); process.exit(2); }

const port = 9300 + Math.floor(Math.random() * 500);
const profile = mkdtempSync(join(tmpdir(), "goguide-chrome-"));
const chrome = spawn(CHROME, [
  "--headless=new", `--remote-debugging-port=${port}`, `--user-data-dir=${profile}`,
  "--no-first-run", "--no-default-browser-check", "--disable-gpu", "about:blank",
], { stdio: "ignore" });

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
async function targetWs() {
  for (let i = 0; i < 50; i++) {
    try {
      const list = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
      const page = list.find((t) => t.type === "page");
      if (page) return page.webSocketDebuggerUrl;
    } catch (e) { /* not up yet */ }
    await sleep(100);
  }
  throw new Error("Chrome did not start");
}

const ws = new WebSocket(await targetWs());
await new Promise((r) => ws.addEventListener("open", r, { once: true }));
let nextId = 1;
const pending = new Map();
const listeners = [];
ws.addEventListener("message", (ev) => {
  const msg = JSON.parse(ev.data);
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); }
  else listeners.forEach((f) => f(msg));
});
const send = (method, params = {}) => new Promise((res, rej) => {
  const id = nextId++;
  pending.set(id, (m) => (m.error ? rej(new Error(method + ": " + m.error.message)) : res(m.result)));
  ws.send(JSON.stringify({ id, method, params }));
});

let problems = [];
listeners.push((m) => {
  if (m.method === "Runtime.exceptionThrown") {
    const d = m.params.exceptionDetails;
    problems.push("exception: " + (d.exception?.description || d.text) + ` (${d.url || ""}:${d.lineNumber})`);
  } else if (m.method === "Runtime.consoleAPICalled" && (m.params.type === "error" || m.params.type === "warning")) {
    problems.push(m.params.type + ": " + m.params.args.map((a) => a.value ?? a.description).join(" "));
  } else if (m.method === "Log.entryAdded" && m.params.entry.level === "error") {
    problems.push("log: " + m.params.entry.text + " " + (m.params.entry.url || ""));
  }
});

await send("Page.enable");
await send("Runtime.enable");
await send("Log.enable");
await send("Emulation.setEmulatedMedia", { media: opt.print ? "print" : "", features: [
  { name: "prefers-color-scheme", value: opt.dark ? "dark" : "light" },
  { name: "prefers-reduced-motion", value: opt.reduced ? "reduce" : "no-preference" },
] });
await send("Emulation.setDeviceMetricsOverride", { width: opt.width, height: opt.height, deviceScaleFactor: 1, mobile: opt.width < 700 });

let failed = 0;
for (const p of opt.pages) {
  problems = [];
  const url = "file://" + resolve(p);
  const loaded = new Promise((r) => listeners.push((m) => m.method === "Page.loadEventFired" && r()));
  await send("Page.navigate", { url });
  await loaded;
  await sleep(400);
  const results = [];
  for (const e of opt.evals) {
    const r = await send("Runtime.evaluate", { expression: e, awaitPromise: true, returnByValue: true });
    if (r.exceptionDetails) problems.push("eval exception: " + (r.exceptionDetails.exception?.description || r.exceptionDetails.text));
    else results.push(r.result.value);
    await sleep(150);
  }
  if (opt.shot) {
    mkdirSync(opt.shot, { recursive: true });
    if (opt.full) {
      const { cssContentSize } = await send("Page.getLayoutMetrics");
      await send("Emulation.setDeviceMetricsOverride", { width: opt.width, height: Math.ceil(cssContentSize.height), deviceScaleFactor: 1, mobile: opt.width < 700 });
      await sleep(200);
    }
    const { data } = await send("Page.captureScreenshot", { format: "png" });
    const file = join(opt.shot, basename(p, ".html") + (opt.dark ? "-dark" : "") + (opt.print ? "-print" : "") + `-${opt.width}.png`);
    writeFileSync(file, Buffer.from(data, "base64"));
    if (opt.full) await send("Emulation.setDeviceMetricsOverride", { width: opt.width, height: opt.height, deviceScaleFactor: 1, mobile: opt.width < 700 });
    results.push("screenshot: " + file);
  }
  const ok = problems.length === 0;
  if (!ok) failed++;
  console.log(`${ok ? "OK  " : "FAIL"} ${p}`);
  for (const pr of problems) console.log("     " + pr);
  for (const r of results) console.log("     → " + (typeof r === "string" ? r : JSON.stringify(r)));
}

ws.close();
chrome.kill();
process.exit(failed ? 1 : 0);
