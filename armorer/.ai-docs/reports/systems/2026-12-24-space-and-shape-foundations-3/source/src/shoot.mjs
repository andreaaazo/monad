// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import fs from "node:fs";
import path from "node:path";

const [, , list, out, port = "9391"] = process.argv;
const jobs = JSON.parse(fs.readFileSync(list, "utf8"));
const base = path.resolve(import.meta.dirname, "..");
fs.mkdirSync(out, {
  recursive: true,
});
const chrome = spawn(
  "/snap/bin/chromium",
  [
    "--headless=new",
    "--disable-gpu",
    "--hide-scrollbars",
    "--no-first-run",
    "--allow-file-access-from-files",
    `--remote-debugging-port=${port}`,
    `--user-data-dir=${base}/profile-${port}`,
    "about:blank",
  ],
  {
    stdio: "ignore",
  },
);
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
let up = false;
for (let i = 0; i < 80 && !up; i++) {
  try {
    await fetch(`http://127.0.0.1:${port}/json/version`);
    up = true;
  } catch {
    await sleep(200);
  }
}
if (!up) {
  console.error("chromium did not start");
  chrome.kill();
  process.exit(1);
}
const KEYS = {
  ArrowDown: 40,
  ArrowUp: 38,
  End: 35,
  Enter: 13,
  Escape: 27,
  Home: 36,
  Tab: 9,
};
const SHIFT = 8;
const FOCUS = `(() => {
  const e = document.activeElement;
  const drawn = e.matches(".run > input") ? e.parentElement : e;
  const c = getComputedStyle(drawn);
  const probe = document.createElement("i");
  probe.style.cssText = "color:var(--color-focus-ring);width:var(--edge-active);position:absolute";
  (e.closest(".page") ?? document.body).append(probe);
  const { color, width } = getComputedStyle(probe);
  probe.remove();
  const q = drawn.getBoundingClientRect();
  const held = e.closest("[data-cover]")?.getBoundingClientRect();
  return {
    menu: document.querySelector("#menu")?.matches(":popover-open") ?? false,
    on: (e.closest("label")?.textContent || e.textContent || e.ariaLabel || e.labels?.[0]?.textContent || e.tagName).trim().slice(0, 32),
    ring: c.outlineStyle === "solid" && c.outlineWidth === width && c.outlineColor === color,
    page: e === document.body,
    seen: !e.closest("[data-blank]"),
    view:
      q.top >= Math.max(0, held?.top ?? 0) - 0.5 &&
      q.bottom <= Math.min(innerHeight, held?.bottom ?? innerHeight) + 0.5,
    chosen: [...document.querySelectorAll(":checked")].map((i) => i.ariaLabel || i.parentElement.textContent),
  };
})()`;
const run = async (job) => {
  const tab = await (
    await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, {
      method: "PUT",
    })
  ).json();
  const ws = new WebSocket(tab.webSocketDebuggerUrl);
  await new Promise((r) => {
    ws.onopen = r;
  });
  let id = 0;
  const wait = new Map();
  ws.onmessage = (e) => {
    const d = JSON.parse(e.data);
    if (d.id) {
      wait.get(d.id)?.(
        d.result ?? {
          error: d.error,
        },
      );
      wait.delete(d.id);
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
  const run = async (expression) => {
    const r = await send("Runtime.evaluate", {
      awaitPromise: true,
      expression,
      returnByValue: true,
    });
    if (r.exceptionDetails)
      console.log(
        job.name,
        "ERROR",
        r.exceptionDetails.exception?.description?.slice(0, 300),
      );
    return r.result?.value;
  };
  await send("Page.enable");
  await send("Emulation.setFocusEmulationEnabled", {
    enabled: true,
  });
  const w = job.w ?? 1440;
  const h = job.h ?? 900;
  await send("Emulation.setDeviceMetricsOverride", {
    deviceScaleFactor: job.s ?? 1,
    height: h,
    mobile: false,
    width: w,
  });
  if (job.noscript)
    await send("Emulation.setScriptExecutionDisabled", {
      value: true,
    });
  const media = [];
  if (job.forced)
    media.push(
      {
        name: "forced-colors",
        value: "active",
      },
      {
        name: "prefers-color-scheme",
        value: job.theme ?? "light",
      },
    );
  if (media.length)
    await send("Emulation.setEmulatedMedia", {
      features: media,
    });
  await send("Page.navigate", {
    url: `file://${base}/${job.page}`,
  });
  await sleep(job.wait ?? 700);
  const css = [
    job.theme ? "" : "",
    job.zoomtext ? `html{font-size:${job.zoomtext}% !important}` : "",
    job.spacing
      ? "*{line-height:1.5 !important;letter-spacing:.12em !important;word-spacing:.16em !important}p{margin-bottom:2em !important}"
      : "",
    job.css ?? "",
  ].join("");
  await run(
    `(async()=>{${job.theme ? `document.documentElement.dataset.theme=${JSON.stringify(job.theme)};` : ""}const s=document.createElement('style');s.textContent=${JSON.stringify(css)};document.head.append(s);await Promise.all([...document.fonts].map(f=>f.load()));await document.fonts.ready;await new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)));return 1})()`,
  );
  const where = async (selector) =>
    run(
      `(() => { const e = document.querySelector(${JSON.stringify(selector)}); e.scrollIntoView({ block: "nearest" }); const q = e.getBoundingClientRect(); return { x: q.left + q.width / 2, y: q.top + q.height / 2, l: q.left, t: q.top, w: q.width, h: q.height }; })()`,
    );
  const mouse = (type, { x, y }, button = "left") =>
    send("Input.dispatchMouseEvent", {
      button: type === "mouseMoved" ? "none" : button,
      buttons: type === "mousePressed" ? 1 : 0,
      clickCount: type === "mouseMoved" ? 0 : 1,
      type,
      x,
      y,
    });
  const step = async (action) => {
    const [kind, value] = Object.entries(action)[0];
    if (kind === "key") {
      const shift = value.startsWith("Shift+");
      const key = value.replace("Shift+", "");
      for (const type of [
        key === "Enter" ? "keyDown" : "rawKeyDown",
        "keyUp",
      ])
        await send("Input.dispatchKeyEvent", {
          code: key,
          key,
          modifiers: shift ? SHIFT : 0,
          text: type === "keyDown" ? "\r" : undefined,
          type,
          windowsVirtualKeyCode: KEYS[key],
        });
    } else if (kind === "leave") {
      await mouse("mouseReleased", value);
      await mouse("mouseMoved", value);
    } else {
      const at = typeof value === "string" ? await where(value) : value;
      await mouse("mouseMoved", at);
      if (kind !== "hover") await mouse("mousePressed", at);
      if (kind === "click") await mouse("mouseReleased", at);
    }
    await sleep(120);
  };
  if (job.act) {
    await run(job.act);
    await sleep(250);
  }
  if (job.resize) {
    await send("Emulation.setDeviceMetricsOverride", {
      deviceScaleFactor: job.s ?? 1,
      height: job.resize.h,
      mobile: false,
      width: job.resize.w,
    });
    await sleep(700);
  }
  for (const action of job.keys ?? []) await step(action);
  const drew = await run(
    "Promise.race([new Promise((r)=>requestAnimationFrame(()=>requestAnimationFrame(()=>requestAnimationFrame(()=>r(true))))),new Promise((r)=>setTimeout(()=>r(false),4000))])",
  );
  if (!drew && !job.noscript) throw new Error("the page draws no frames");
  const faces = await run(
    "[...document.fonts].map(f=>f.family+' '+f.weight+' '+f.status).filter(f=>!f.endsWith('loaded')).concat(document.fonts.size?[]:['no faces']).join()",
  );
  if (faces) console.log(job.name, "FONTS", faces);
  if (job.walk) {
    const stops = [];
    for (const action of job.walk) {
      await step(action);
      stops.push({
        after: action,
        ...(await run(FOCUS)),
      });
    }
    fs.writeFileSync(`${out}/${job.name}.json`, JSON.stringify(stops));
  }
  for (const { clip, name, steps } of job.series ?? []) {
    for (const action of steps) await step(action);
    const q = await where(clip);
    const shot = await send("Page.captureScreenshot", {
      clip: {
        height: Math.ceil(q.h) + 16,
        scale: 1,
        width: Math.ceil(q.w) + 16,
        x: Math.floor(q.l) - 8,
        y: Math.floor(q.t) - 8,
      },
      format: "png",
    });
    fs.writeFileSync(`${out}/${name}.png`, Buffer.from(shot.data, "base64"));
  }
  if (job.pdf) {
    const pdf = await send("Page.printToPDF", {
      generateTaggedPDF: true,
      preferCSSPageSize: true,
      printBackground: true,
    });
    fs.writeFileSync(`${out}/${job.name}.pdf`, Buffer.from(pdf.data, "base64"));
  }
  if (job.eval) {
    const file = path.resolve(base, job.eval);
    const page = path.basename(job.page, ".html");
    if (path.basename(job.eval) === "measure.js") {
      const given = {
        allowed: JSON.parse(
          fs.readFileSync(`${base}/src/allowed.json`, "utf8"),
        ),
        away: job.away,
        faces: JSON.parse(fs.readFileSync(`${base}/src/faces.json`, "utf8")),
        list: JSON.parse(
          fs.readFileSync(
            `${base}/src/groups/${job.list ?? page}.json`,
            "utf8",
          ),
        ),
        paints: JSON.parse(fs.readFileSync(`${base}/out/paints.json`, "utf8")),
        pairs: JSON.parse(fs.readFileSync(`${base}/src/pairs.json`, "utf8")),
        relations: JSON.parse(
          fs.readFileSync(`${base}/src/steps.json`, "utf8"),
        ),
        styles: JSON.parse(fs.readFileSync(`${base}/out/styles.json`, "utf8")),
      };
      await run(`globalThis.GIVEN = ${JSON.stringify(given)}; 1`);
    }
    fs.writeFileSync(
      `${out}/${job.name}.json`,
      String(await run(fs.readFileSync(file, "utf8"))),
    );
  }
  if (job.ax) {
    const { nodes } = await send("Accessibility.getFullAXTree");
    const seen = nodes
      .filter((n) => !n.ignored)
      .map((n) => ({
        name: n.name?.value,
        role: n.role?.value,
      }));
    fs.writeFileSync(`${out}/${job.name}.json`, JSON.stringify(seen));
  }
  if (job.pick)
    job.y = await run(
      `Math.max(0,Math.round(document.querySelector(${JSON.stringify(job.pick)}).getBoundingClientRect().top+scrollY)-${job.above ?? 24})`,
    );
  if (job.shot !== false && !job.pdf) {
    const height = await run("document.documentElement.scrollHeight");
    const clip = job.full
      ? {
          height: Math.min(
            height - (job.y ?? 0),
            job.full === true ? 16000 : job.full,
          ),
          scale: 1,
          width: w,
          x: 0,
          y: job.y ?? 0,
        }
      : {
          height: h,
          scale: 1,
          width: w,
          x: 0,
          y: job.y ?? 0,
        };
    const shot = await send("Page.captureScreenshot", {
      captureBeyondViewport: !(job.forced || job.still),
      ...(job.still
        ? {}
        : {
            clip,
          }),
      format: "png",
    });
    fs.writeFileSync(
      `${out}/${job.name}.png`,
      Buffer.from(shot.data, "base64"),
    );
  }
  ws.close();
  await fetch(`http://127.0.0.1:${port}/json/close/${tab.id}`);
};
const queue = [
  ...jobs,
];
await Promise.all(
  Array.from(
    {
      length: 4,
    },
    async () => {
      while (queue.length) {
        const job = queue.shift();
        try {
          await run(job);
        } catch (e) {
          console.log(job.name, "FAIL", e.message);
        }
      }
    },
  ),
);
chrome.kill("SIGTERM");
process.exit(0);
