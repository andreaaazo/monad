// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";
import path from "node:path";

const [, , port, jobsFile, outDir, conc = "6"] = process.argv;
const jobs = JSON.parse(fs.readFileSync(jobsFile, "utf8"));
const base = `http://127.0.0.1:${port}`;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
async function open() {
  const t = await (
    await fetch(`${base}/json/new?about:blank`, {
      method: "PUT",
    })
  ).json();
  const ws = new WebSocket(t.webSocketDebuggerUrl);
  await new Promise((r, j) => {
    ws.onopen = r;
    ws.onerror = j;
  });
  let id = 0;
  const wait = new Map();
  const ev = [];
  ws.onmessage = (m) => {
    const d = JSON.parse(m.data);
    if (d.id) {
      const p = wait.get(d.id);
      wait.delete(d.id);
      d.error ? p[1](new Error(d.error.message)) : p[0](d.result);
    } else ev.push(d.method);
  };
  const send = (method, params = {}) =>
    new Promise((r, j) => {
      const n = ++id;
      wait.set(n, [
        r,
        j,
      ]);
      ws.send(
        JSON.stringify({
          id: n,
          method,
          params,
        }),
      );
    });
  return {
    close: async () => {
      ws.close();
      await fetch(`${base}/json/close/${t.id}`);
    },
    ev,
    send,
  };
}
async function run(job) {
  const p = await open();
  const w = job.w || 1440,
    h = job.h || 900,
    dpr = job.dpr || 1;
  try {
    await p.send("Page.enable");
    await p.send("Runtime.enable");
    await p.send("Emulation.setDeviceMetricsOverride", {
      deviceScaleFactor: dpr,
      height: h,
      mobile: w < 600,
      width: w,
    });
    if (job.dark || job.forced)
      await p.send("Emulation.setEmulatedMedia", {
        features: [
          ...(job.dark
            ? [
                {
                  name: "prefers-color-scheme",
                  value: "dark",
                },
              ]
            : []),
          ...(job.forced
            ? [
                {
                  name: "forced-colors",
                  value: "active",
                },
              ]
            : []),
        ],
      });
    const nav = await p.send("Page.navigate", {
      url: job.url,
    });
    if (nav.errorText) throw new Error(nav.errorText);
    const t0 = Date.now();
    while (!p.ev.includes("Page.loadEventFired") && Date.now() - t0 < 20000)
      await sleep(100);
    await sleep(job.wait || 3000);
    const evalJs = async (e) => {
      const r = await p.send("Runtime.evaluate", {
        awaitPromise: true,
        expression: e,
        returnByValue: true,
      });
      if (r.exceptionDetails)
        throw new Error(
          r.exceptionDetails.exception?.description || r.exceptionDetails.text,
        );
      return r.result.value;
    };
    if (job.pre) {
      await evalJs(job.pre);
      await sleep(job.preWait || 1200);
    }
    await evalJs(
      `(()=>{const re=/^(accept|accept all|accept all cookies|reject all|reject|decline|got it|agree|allow all|ok|dismiss|reject optional|accept cookies|no, thanks)$/i;for(const b of document.querySelectorAll('button,a[role=button]'))if(re.test((b.textContent||'').trim())){b.click();break}})()`,
    ).catch(() => {});
    await sleep(400);
    if (job.scroll) {
      await evalJs(
        `(()=>{const q=${JSON.stringify(job.scroll)};const all=[...document.querySelectorAll('h1,h2,h3,h4,p,th,button')];const e=(/^[#.\\[]/.test(q)?document.querySelector(q):all.find(x=>x.textContent.trim().startsWith(q)));if(!e)throw new Error('no scroll target '+q);e.scrollIntoView({block:'start'});window.scrollBy(0,-${job.above ?? 90})})()`,
      );
      await sleep(1200);
    }
    const info = await evalJs(`({title:document.title,url:location.href})`);
    let measure;
    if (job.measure) measure = await evalJs(job.measure);
    let text;
    if (job.text)
      text = await evalJs(
        `(document.querySelector(${JSON.stringify(job.text === true ? "main" : job.text)})||document.body).innerText`,
      );
    const file = path.join(outDir, `${job.name}.png`);
    if (!job.noshot) {
      const s = await p.send("Page.captureScreenshot", {
        format: "png",
        ...(job.clip
          ? {
              clip: {
                ...job.clip,
                scale: 1,
              },
            }
          : {}),
      });
      fs.writeFileSync(file, Buffer.from(s.data, "base64"));
    }
    if (text) fs.writeFileSync(path.join(outDir, `${job.name}.page.txt`), text);
    return {
      name: job.name,
      ok: true,
      ...info,
      measure,
    };
  } catch (e) {
    return {
      error: String(e.message).slice(0, 200),
      name: job.name,
      ok: false,
      url: job.url,
    };
  } finally {
    await p.close().catch(() => {});
  }
}
const out = [];
const q = [
  ...jobs,
];
await Promise.all(
  Array.from(
    {
      length: Number(conc),
    },
    async () => {
      while (q.length) out.push(await run(q.shift()));
    },
  ),
);
out.sort((a, b) => a.name.localeCompare(b.name));
fs.writeFileSync(
  path.join(outDir, `result-${path.basename(jobsFile)}`),
  JSON.stringify(out, null, 1),
);
for (const r of out)
  console.log(
    r.ok ? "ok  " : "FAIL",
    r.name,
    r.ok ? `${r.title.slice(0, 70)} | ${r.url}` : r.error,
  );
process.exit(0);
