// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
const bin = process.env.HOME + "/.local/share/mise/installs/http-chrome-headless-shell/159.0.8154.112/chrome-headless-shell";
export const start = async (flags = []) => {
  const dir = mkdtempSync(join(process.env.CLAUDE_JOB_DIR + "/tmp", "prof-"));
  const p = spawn(bin, ["--remote-debugging-port=0", "--user-data-dir=" + dir, "--no-first-run", "--no-sandbox", "--host-resolver-rules=MAP * ~NOTFOUND", ...(flags.includes("--show") ? [] : ["--hide-scrollbars"]), "--allow-file-access-from-files", ...flags.filter((f) => f !== "--show"), "about:blank"], { stdio: ["ignore", "ignore", "pipe"] });
  const url = await new Promise((ok, no) => { let b = ""; p.stderr.on("data", (d) => { b += d; const m = b.match(/ws:\/\/\S+/); if (m) ok(m[0]); }); p.on("exit", () => no(new Error("exit " + b))); });
  const ws = new WebSocket(url); await new Promise((r) => (ws.onopen = r));
  let id = 0; const wait = new Map(); const subs = [];
  ws.onmessage = ({ data }) => { const m = JSON.parse(data); if (m.id) { const [ok, no] = wait.get(m.id); wait.delete(m.id); m.error ? no(new Error(JSON.stringify(m.error))) : ok(m.result); } else for (const s of [...subs]) s(m); };
  const send = (method, params = {}, sessionId) => new Promise((ok, no) => { wait.set(++id, [ok, no]); ws.send(JSON.stringify({ id, method, params, sessionId })); });
  const { targetId } = await send("Target.createTarget", { url: "about:blank" });
  const { sessionId: s } = await send("Target.attachToTarget", { targetId, flatten: true });
  const t = (m, q) => send(m, q, s); await t("Page.enable"); await t("Runtime.enable");
  const evaluate = async (e) => { const r = await t("Runtime.evaluate", { expression: e, awaitPromise: true, returnByValue: true }); if (r.exceptionDetails) throw new Error(JSON.stringify(r.exceptionDetails)); return r.result.value; };
  return {
    t, evaluate,
    size: (width, height = 900, deviceScaleFactor = 1, mobile = false) => t("Emulation.setDeviceMetricsOverride", { width, height, deviceScaleFactor, mobile }),
    media: (o) => t("Emulation.setEmulatedMedia", { features: Object.entries(o).map(([name, value]) => ({ name, value })) }),
    open: async (u, prep = "") => { const done = new Promise((r) => { const f = (m) => { if (m.method === "Page.loadEventFired") { subs.splice(subs.indexOf(f), 1); r(); } }; subs.push(f); }); await t("Page.navigate", { url: u }); await done; await evaluate(`(async()=>{${prep};await document.fonts.ready;await Promise.all([...document.fonts].map(f=>f.status==='loading'?f.loaded:0));await new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)))})()`); },
    shot: async (file, full = true) => { const { data } = await t("Page.captureScreenshot", { format: "png", captureBeyondViewport: full, ...(full ? { clip: await evaluate("({x:0,y:0,width:document.documentElement.clientWidth,height:Math.max(document.documentElement.scrollHeight,1),scale:1})") } : {}) }); writeFileSync(file, Buffer.from(data, "base64")); },
    pdf: async (file, o = {}) => { const { data } = await t("Page.printToPDF", { preferCSSPageSize: false, paperWidth: 8.27, paperHeight: 11.69, printBackground: true, ...o }); writeFileSync(file, Buffer.from(data, "base64")); },
    stop: () => { ws.close(); p.kill(); },
  };
};
