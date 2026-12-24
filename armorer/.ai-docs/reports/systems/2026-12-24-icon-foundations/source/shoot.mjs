// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { resolve } from "node:path";

const jobs = JSON.parse(readFileSync(process.argv[2], "utf8"));
const profile = mkdtempSync(`${homedir()}/snap/chromium/common/icon-tool-`);
const chrome = spawn(
  "chromium",
  [
    "--headless=new",
    "--remote-debugging-port=0",
    `--user-data-dir=${profile}`,
    "--no-first-run",
    "--hide-scrollbars",
    "--disable-gpu",
    "--allow-file-access-from-files",
    "--font-render-hinting=none",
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
const gone = new Promise((r) => chrome.on("exit", r));
const port = await new Promise((r, j) => {
  let text = "";
  const t = setTimeout(() => j(new Error("chromium did not start")), 20000);
  chrome.stderr.on("data", (d) => {
    text += d;
    const m = text.match(/ws:\/\/127\.0\.0\.1:(\d+)/);
    if (m) {
      clearTimeout(t);
      r(m[1]);
    }
  });
});
const target = await (
  await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, {
    method: "PUT",
  })
).json();
const ws = new WebSocket(target.webSocketDebuggerUrl);
await new Promise((r) =>
  ws.addEventListener("open", r, {
    once: true,
  }),
);
let id = 0;
const wait = new Map();
const events = [];
ws.addEventListener("message", (e) => {
  const m = JSON.parse(e.data);
  if (m.id) {
    wait.get(m.id)(m);
    wait.delete(m.id);
  } else events.push(m);
});
const send = (method, params = {}) =>
  new Promise((ok, no) => {
    const i = ++id;
    wait.set(i, (m) =>
      m.error ? no(new Error(`${method}: ${m.error.message}`)) : ok(m.result),
    );
    ws.send(
      JSON.stringify({
        id: i,
        method,
        params,
      }),
    );
  });
const ev = async (expression) => {
  const r = await send("Runtime.evaluate", {
    awaitPromise: true,
    expression,
    returnByValue: true,
  });
  if (r.exceptionDetails)
    throw new Error(JSON.stringify(r.exceptionDetails).slice(0, 600));
  return r.result.value;
};
const settle = () =>
  ev(
    "document.fonts.ready.then(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(()=>r(1)))))",
  );
let failed = 0;
try {
  await send("Page.enable");
  await send("Log.enable");
  await send("Accessibility.enable");
  for (const job of jobs) {
    const w = job.w ?? 1440;
    const h = job.h ?? 900;
    const features = [
      {
        name: "prefers-color-scheme",
        value: job.system ?? "light",
      },
    ];
    if (job.forced)
      features.push({
        name: "forced-colors",
        value: "active",
      });
    await send("Emulation.setEmulatedMedia", {
      features,
      media: job.media ?? "",
    });
    await send("Emulation.setDeviceMetricsOverride", {
      deviceScaleFactor: job.scale ?? 1,
      height: h,
      mobile: false,
      width: w,
    });
    await send("Page.navigate", {
      url: `file://${resolve(job.page)}`,
    });
    for (let i = 0; i < 200; i++) {
      await new Promise((r) => setTimeout(r, 25));
      if (
        (await ev("location.href + document.readyState")) ===
        `file://${resolve(job.page)}complete`
      )
        break;
    }
    for (const [key, value] of Object.entries(job.data ?? {}))
      await ev(
        value === null
          ? `delete document.documentElement.dataset[${JSON.stringify(key)}];1`
          : `document.documentElement.dataset[${JSON.stringify(key)}]=${JSON.stringify(value)};1`,
      );
    if (job.text)
      await ev(`document.documentElement.style.fontSize="${job.text}%";1`);
    if (job.run) await ev(job.run);
    await settle();
    if (job.probe) {
      const got = await ev(
        `(${readFileSync(job.probe, "utf8").trim().replace(/;$/, "")})()`,
      );
      writeFileSync(job.out, `${JSON.stringify(got, null, 1)}\n`);
    } else if (job.tree) {
      const { nodes } = await send("Accessibility.getFullAXTree");
      writeFileSync(
        job.out,
        `${JSON.stringify(
          nodes
            .filter((n) => !n.ignored)
            .map((n) => [
              n.role?.value,
              n.name?.value ?? "",
              n.description?.value ?? "",
            ]),
          null,
          0,
        ).replaceAll("],[", "],\n[")}\n`,
      );
    } else if (job.pdf) {
      const r = await send("Page.printToPDF", {
        generateDocumentOutline: true,
        generateTaggedPDF: true,
        preferCSSPageSize: true,
        printBackground: true,
      });
      writeFileSync(job.out, Buffer.from(r.data, "base64"));
    } else {
      let clip = null;
      if (job.clip)
        clip = await ev(
          `(()=>{const r=document.querySelector(${JSON.stringify(job.clip)}).getBoundingClientRect();return {x:Math.floor(r.x+scrollX),y:Math.floor(r.y+scrollY),width:Math.ceil(r.width),height:Math.ceil(r.height),scale:1}})()`,
        );
      else if (job.full) {
        await send("Emulation.setDeviceMetricsOverride", {
          deviceScaleFactor: job.scale ?? 1,
          height: await ev("Math.ceil(document.documentElement.scrollHeight)"),
          mobile: false,
          width: w,
        });
        await settle();
      }
      const r = await send("Page.captureScreenshot", {
        format: "png",
        ...(clip
          ? {
              captureBeyondViewport: true,
              clip,
            }
          : {}),
      });
      writeFileSync(job.out, Buffer.from(r.data, "base64"));
    }
    const faults = events
      .splice(0)
      .filter(
        (e) =>
          e.method === "Log.entryAdded" && e.params.entry.level === "error",
      );
    for (const f of faults) {
      failed++;
      console.error("FAULT", job.out, f.params.entry.text, f.params.entry.url);
    }
  }
  console.log(`${jobs.length} jobs, ${failed} faults`);
} finally {
  chrome.kill();
  await gone;
  await new Promise((r) => setTimeout(r, 300));
  rmSync(profile, {
    force: true,
    maxRetries: 8,
    recursive: true,
    retryDelay: 150,
  });
}
process.exit(failed ? 1 : 0);
