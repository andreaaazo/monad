// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import fs from "node:fs";

const [, , list, out, port = "9377"] = process.argv;
const jobs = JSON.parse(fs.readFileSync(list));
fs.mkdirSync(out, {
  recursive: true,
});
const ch = spawn(
  "/snap/bin/chromium",
  [
    "--headless=new",
    "--disable-gpu",
    "--hide-scrollbars",
    "--no-first-run",
    "--remote-debugging-port=" + port,
    "--user-data-dir=" +
      process.env.HOME +
      "/snap/chromium/common/armorer-type-foundations/profile-" +
      port,
    "about:blank",
  ],
  {
    stdio: "ignore",
  },
);
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
let ok = false;
for (let i = 0; i < 60 && !ok; i++) {
  try {
    await fetch(`http://127.0.0.1:${port}/json/version`);
    ok = true;
  } catch {
    await sleep(250);
  }
}
if (!ok) {
  console.error("chromium did not start");
  ch.kill();
  process.exit(1);
}
const COLLECT = `(()=>{const m={};const w=document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT);let n;while(n=w.nextNode()){const t=n.nodeValue.trim();if(!t)continue;const e=n.parentElement;const r=e.getBoundingClientRect();if(r.width<2||r.height<2)continue;const c=getComputedStyle(e);if(c.visibility==='hidden'||c.display==='none')continue;const k=[c.fontFamily.split(',')[0].replace(/"/g,''),c.fontSize,c.lineHeight,c.fontWeight,c.letterSpacing,c.fontVariantNumeric,c.fontFeatureSettings].join(' | ');(m[k]??={n:0,s:t.slice(0,50)}).n+=t.length}return JSON.stringify(Object.entries(m).sort((a,b)=>b[1].n-a[1].n).slice(0,60))})()`;
async function run(j) {
  const t = await (
    await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, {
      method: "PUT",
    })
  ).json();
  const ws = new WebSocket(t.webSocketDebuggerUrl);
  await new Promise((r) => (ws.onopen = r));
  let id = 0;
  const p = new Map();
  ws.onmessage = (e) => {
    const d = JSON.parse(e.data);
    if (d.id && p.has(d.id)) {
      p.get(d.id)(
        d.result ?? {
          error: d.error,
        },
      );
      p.delete(d.id);
    }
  };
  const send = (method, params = {}) =>
    new Promise((r) => {
      const i = ++id;
      p.set(i, r);
      ws.send(
        JSON.stringify({
          id: i,
          method,
          params,
        }),
      );
    });
  const ev = async (x) =>
    (
      await send("Runtime.evaluate", {
        awaitPromise: true,
        expression: x,
        returnByValue: true,
      })
    ).result?.value;
  await send("Page.enable");
  await send("Emulation.setDeviceMetricsOverride", {
    deviceScaleFactor: j.s ?? 1,
    height: j.h ?? 1800,
    mobile: false,
    width: j.w ?? 1440,
  });
  await send("Page.navigate", {
    url: j.url,
  });
  await sleep(j.wait ?? 7000);
  if (j.pre) {
    await ev(j.pre);
    await sleep(1200);
  }
  if (j.y) {
    await ev(`window.scrollTo(0,${j.y})`);
    await sleep(800);
  }
  await ev("document.fonts.ready.then(()=>1)");
  const r = {
    height: await ev("document.documentElement.scrollHeight"),
    title: await ev("document.title"),
    url: j.url,
  };
  fs.writeFileSync(`${out}/${j.name}.styles.json`, (await ev(COLLECT)) ?? "[]");
  fs.writeFileSync(
    `${out}/${j.name}.text`,
    (await ev("document.body.innerText")) ?? "",
  );
  if (j.eval)
    fs.writeFileSync(`${out}/${j.name}.eval.json`, String(await ev(j.eval)));
  const s = await send("Page.captureScreenshot", {
    format: "png",
    ...(j.full
      ? {
          captureBeyondViewport: true,
          clip: {
            height: Math.min(r.height, j.full),
            scale: 1,
            width: j.w ?? 1440,
            x: 0,
            y: 0,
          },
        }
      : {}),
  });
  if (s.data)
    fs.writeFileSync(`${out}/${j.name}.png`, Buffer.from(s.data, "base64"));
  console.log(j.name, r.title, "|", r.height, s.data ? "ok" : "NO SHOT");
  ws.close();
  await fetch(`http://127.0.0.1:${port}/json/close/${t.id}`);
}
const q = [
  ...jobs,
];
await Promise.all(
  Array.from(
    {
      length: 5,
    },
    async () => {
      while (q.length) {
        const j = q.shift();
        try {
          await run(j);
        } catch (e) {
          console.log(j.name, "FAIL", e.message);
        }
      }
    },
  ),
);
ch.kill("SIGTERM");
process.exit(0);
