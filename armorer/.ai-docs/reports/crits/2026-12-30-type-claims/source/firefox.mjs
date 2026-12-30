// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import fs from "node:fs";
import http from "node:http";
import path from "node:path";

const R = process.argv[3];
const srv = http
  .createServer((q, r) => {
    const f = path.join(R, decodeURIComponent(q.url.split("?")[0]));
    fs.readFile(f, (e, d) => {
      if (e) {
        r.writeHead(404);
        return r.end();
      }
      r.writeHead(200, {
        "content-type":
          {
            ".css": "text/css",
            ".html": "text/html",
            ".ttf": "font/ttf",
            ".woff2": "font/woff2",
          }[path.extname(f)] || "application/octet-stream",
      });
      r.end(d);
    });
  })
  .listen(0, "127.0.0.1");
await new Promise((r) => srv.on("listening", r));
const base = "http://127.0.0.1:" + srv.address().port + "/";
const home = process.env.HOME + "/snap/firefox/common";
const dir = fs.mkdtempSync(home + "/crit-");
fs.writeFileSync(
  dir + "/user.js",
  'user_pref("browser.shell.checkDefaultBrowser",false);user_pref("toolkit.telemetry.enabled",false);user_pref("datareporting.policy.dataSubmissionEnabled",false);user_pref("app.update.enabled",false);user_pref("network.captive-portal-service.enabled",false);user_pref("network.connectivity-service.enabled",false);user_pref("browser.startup.homepage_override.mstone","ignore");',
);
const p = spawn(
  "firefox",
  [
    "--headless",
    "--no-remote",
    "--profile",
    dir,
    "--remote-debugging-port=0",
    "about:blank",
  ],
  {
    stdio: [
      "ignore",
      "pipe",
      "pipe",
    ],
  },
);
let b = "";
const url = await new Promise((ok, no) => {
  const f = (d) => {
    b += d;
    const m = b.match(/WebDriver BiDi listening on (ws:\/\/\S+)/);
    if (m) ok(m[1]);
  };
  p.stderr.on("data", f);
  p.stdout.on("data", f);
  p.on("exit", () => no(new Error("exit " + b)));
});
const s = new WebSocket(url + "/session");
await new Promise((r, n) => {
  s.onopen = r;
  s.onerror = (e) => n(new Error("ws"));
});
let id = 0;
const w = new Map();
s.onmessage = (m) => {
  const d = JSON.parse(m.data);
  if (w.has(d.id)) {
    const [o, n] = w.get(d.id);
    d.type === "error" ? n(new Error(d.message)) : o(d.result);
  }
};
const send = (method, params = {}) =>
  new Promise((o, n) => {
    w.set(++id, [
      o,
      n,
    ]);
    s.send(
      JSON.stringify({
        id,
        method,
        params,
      }),
    );
  });
try {
  const se = await send("session.new", {
    capabilities: {},
  });
  console.log(se.capabilities.browserName, se.capabilities.browserVersion);
  const { context } = await send("browsingContext.create", {
    type: "tab",
  });
  for (const c of JSON.parse(fs.readFileSync(process.argv[2]))) {
    await send("browsingContext.setViewport", {
      context,
      viewport: {
        height: c.h || 900,
        width: c.w,
      },
    });
    await send("browsingContext.navigate", {
      context,
      url: base + (c.side || "after") + "/" + (c.page || "page.html"),
      wait: "complete",
    });
    const fn = `async()=>{const c=document.querySelector('[class^=type-claim]'),p=document.querySelector('.result > :last-child');
   ${c.value ? `c.textContent=${JSON.stringify(c.value)};` : ""}${c.cls ? `c.className=${JSON.stringify(c.cls)};` : ""}${c.proof ? `p.textContent=${JSON.stringify(c.proof)};` : ""}${c.ctx ? `document.documentElement.dataset.context=${JSON.stringify(c.ctx)};` : ""}
   await document.fonts.ready;await new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)));
   const f=n=>Math.round(n*10)/10;const R=document.createRange();R.selectNodeContents(p);const pr=[...R.getClientRects()];R.selectNodeContents(c);const cr=[...R.getClientRects()];
   const a=c.getBoundingClientRect(),q=p.getBoundingClientRect();
   return JSON.stringify({textFit:CSS.supports('text-fit','shrink per-line-all'),textBox:CSS.supports('text-box','trim-both cap alphabetic'),pretty:CSS.supports('text-wrap-style','pretty'),size:getComputedStyle(c).fontSize,claimLines:new Set(cr.map(x=>Math.round(x.top))).size,proofLines:new Set(pr.map(x=>Math.round(x.top))).size,claim:[f(a.top),f(a.bottom)],proof:[f(q.top),f(q.bottom)],scrollW:document.documentElement.scrollWidth,font:document.fonts.check('58px Barlow')})}`;
    const r = await send("script.callFunction", {
      awaitPromise: true,
      functionDeclaration: fn,
      target: {
        context,
      },
    });
    console.log(
      c.name.padEnd(24),
      r.result ? r.result.value : JSON.stringify(r),
    );
    const sh = await send("browsingContext.captureScreenshot", {
      context,
      origin: "document",
    });
    fs.writeFileSync(`${R}/out/${c.name}.png`, Buffer.from(sh.data, "base64"));
  }
} finally {
  try {
    await send("browser.close");
  } catch {}
  s.close();
  p.kill();
  srv.close();
  await new Promise((r) => setTimeout(r, 800));
  fs.rmSync(dir, {
    force: true,
    recursive: true,
  });
}
process.exit(0);
