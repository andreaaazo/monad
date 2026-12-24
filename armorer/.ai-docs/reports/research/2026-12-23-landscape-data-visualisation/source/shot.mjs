// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
// Opens each page of a list in the Chromium of the machine, saves its image and runs probe.js or census.js in it.
// Run: node shot.mjs jobs.json
import { spawn } from "node:child_process";
import { createHash } from "node:crypto";
import {
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { homedir } from "node:os";

const jobs = JSON.parse(readFileSync(process.argv[2], "utf8"));
const probeSrc = readFileSync(new URL("./probe.js", import.meta.url), "utf8")
  .trim()
  .replace(/;$/, "");
const REF = homedir() + "/.local/share/armorer/references/";
const OUT = new URL("./out/", import.meta.url).pathname;
mkdirSync(OUT, {
  recursive: true,
});
const profile = mkdtempSync(homedir() + "/snap/chromium/common/dv-");
const chrome = spawn(
  "chromium",
  [
    "--headless=new",
    "--remote-debugging-port=0",
    `--user-data-dir=${profile}`,
    "--no-first-run",
    "--hide-scrollbars",
    "--disable-gpu",
    "--lang=en-US",
    "about:blank",
  ],
  {
    stdio: [
      "ignore",
      "ignore",
      "pipe",
    ],
  },
);
const port = await new Promise((r, j) => {
  let b = "";
  const t = setTimeout(() => j(new Error("no start")), 30000);
  chrome.stderr.on("data", (d) => {
    b += d;
    const m = b.match(/ws:\/\/127\.0\.0\.1:(\d+)/);
    if (m) {
      clearTimeout(t);
      r(m[1]);
    }
  });
});
const ver = (
  await (await fetch(`http://127.0.0.1:${port}/json/version`)).json()
).Browser;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
async function run(j) {
  const t = await (
    await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, {
      method: "PUT",
    })
  ).json();
  const ws = new WebSocket(t.webSocketDebuggerUrl);
  await new Promise((r) => (ws.onopen = r));
  let id = 0;
  const wait = new Map();
  ws.onmessage = (e) => {
    const m = JSON.parse(e.data);
    if (m.id && wait.has(m.id)) {
      wait.get(m.id)(m);
      wait.delete(m.id);
    }
  };
  const send = (method, params = {}) =>
    new Promise((r) => {
      const i = ++id;
      wait.set(i, r);
      ws.send(
        JSON.stringify({
          id: i,
          method,
          params,
        }),
      );
    });
  const w = j.w ?? 1440,
    h = j.h ?? 900;
  await send("Page.enable");
  await send("Runtime.enable");
  await send("Emulation.setDeviceMetricsOverride", {
    deviceScaleFactor: j.scale ?? 1,
    height: h,
    mobile: w < 600,
    width: w,
  });
  const ev = async (expression) => {
    const r = await send("Runtime.evaluate", {
      awaitPromise: true,
      expression,
      returnByValue: true,
    });
    if (r.result?.exceptionDetails)
      return (
        "ERR " +
        JSON.stringify(
          r.result.exceptionDetails.exception?.description ??
            r.result.exceptionDetails.text,
        ).slice(0, 300)
      );
    return r.result?.result?.value;
  };
  await send("Page.navigate", {
    url: j.url,
  });
  await sleep(j.wait ?? 6000);
  await ev(
    `(()=>{const re=/^(accept( all)?( cookies)?|reject( all)?|reject additional cookies|i agree|agree|got it|ok|allow all|yes, i.?m happy|yes, i accept|only necessary|necessary only|no,? thanks?|continue|decline( all)?|deny|refuse|akzeptieren|alle akzeptieren)$/i;const go=(d)=>{for(const b of d.querySelectorAll('button,a[role=button],[role=button]')){if(re.test((b.innerText||'').trim())){b.click();return 1}}return 0};go(document)})()`,
  );
  await sleep(800);
  if (j.js) console.log(j.name, "js:", JSON.stringify(await ev(j.js)));
  if (j.scroll) {
    await ev(
      `(async()=>{const H=document.documentElement.scrollHeight;for(let y=0;y<Math.min(H,${j.scroll === true ? 20000 : j.scroll});y+=700){scrollTo(0,y);await new Promise(r=>setTimeout(r,150))}scrollTo(0,0)})()`,
    );
    await sleep(1500);
  }
  if (j.js2) console.log(j.name, "js2:", JSON.stringify(await ev(j.js2)));
  let clip;
  if (j.sel) {
    const b = await ev(
      `(()=>{const l=[...document.querySelectorAll(${JSON.stringify(j.sel)})].filter(e=>e.getBoundingClientRect().width>40);const e=l[${j.nth ?? 0}];if(!e)return null;const r=e.getBoundingClientRect();return {x:r.x+scrollX,y:r.y+scrollY,width:r.width,height:r.height,n:l.length}})()`,
    );
    if (!b || typeof b === "string") {
      console.log(j.name, "NO SEL", j.sel, b);
    } else {
      const p = j.pad ?? 16;
      clip = {
        height: Math.min(b.height + 2 * p, j.maxh ?? 1600),
        scale: 1,
        width: b.width + 2 * p,
        x: Math.max(0, b.x - p),
        y: Math.max(0, b.y - p),
      };
      console.log(j.name, "box", JSON.stringify(b));
    }
  } else if (j.y !== undefined)
    clip = {
      height: h,
      scale: 1,
      width: w,
      x: 0,
      y: j.y,
    };
  if (j.info !== false) {
    const info = await ev(
      `JSON.stringify({t:document.title,u:location.href,H:document.documentElement.scrollHeight,svg:document.querySelectorAll('svg').length,ifr:[...document.querySelectorAll('iframe')].map(f=>f.src).filter(s=>s&&!/ads|consent|google|facebook/i.test(s)).slice(0,8)})`,
    );
    console.log(j.name, info);
  }
  if (j.probe) {
    const res = await ev(
      `(${probeSrc})(${JSON.stringify(j.probe === true ? "body" : j.probe)}, ${j.probeNth ?? 0})`,
    );
    writeFileSync(
      OUT + j.name + ".probe.json",
      typeof res === "string" ? res : JSON.stringify(res),
    );
    console.log(j.name, "probe", String(res).slice(0, j.show ?? 2500));
  }
  if (j.text) {
    const res = await ev(
      `(document.querySelector(${JSON.stringify(j.text === true ? "main" : j.text)})||document.body).innerText`,
    );
    writeFileSync(OUT + j.name + ".txt", String(res));
    console.log(j.name, "text", String(res).length);
  }
  if (j.shot !== false) {
    const r = await send("Page.captureScreenshot", {
      captureBeyondViewport: !!clip,
      format: "png",
      ...(clip
        ? {
            clip,
          }
        : {}),
    });
    if (r.result?.data) {
      const buf = Buffer.from(r.result.data, "base64");
      const dir = j.ref ? REF : OUT;
      const fn = j.ref ? `${j.name}-2026-12-23` : j.name;
      writeFileSync(dir + fn + ".png", buf);
      if (j.ref)
        writeFileSync(
          REF + fn + ".txt",
          `origin: ${j.url}\ndate: 2026-12-23\ntool: ${ver} headless, scale ${j.scale ?? 1}\nsize: ${clip ? Math.round(clip.width) + "x" + Math.round(clip.height) + ", cut from a window of " + w + "x" + h : w + "x" + h}\nshows: ${j.shows ?? ""}\nsha256: ${createHash("sha256").update(buf).digest("hex")}\n`,
        );
      console.log(j.name, "saved", dir + fn + ".png");
    } else console.log(j.name, "shot failed", JSON.stringify(r).slice(0, 200));
  }
  ws.close();
  await fetch(`http://127.0.0.1:${port}/json/close/${t.id}`);
}
const q = [
  ...jobs,
];
const N = 4;
await Promise.all(
  Array.from(
    {
      length: N,
    },
    async () => {
      while (q.length) {
        const j = q.shift();
        try {
          await Promise.race([
            run(j),
            sleep(70000).then(() => {
              throw new Error("timeout");
            }),
          ]);
        } catch (e) {
          console.log(j.name, "FAIL", e.message);
        }
      }
    },
  ),
);
chrome.kill();
chrome.on("exit", () => {
  try {
    rmSync(profile, {
      force: true,
      maxRetries: 8,
      recursive: true,
      retryDelay: 200,
    });
  } catch {}
  process.exit(0);
});
setTimeout(() => process.exit(0), 8000);
