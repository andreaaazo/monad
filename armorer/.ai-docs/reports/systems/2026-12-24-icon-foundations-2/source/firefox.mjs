// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import {
  cpSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { homedir } from "node:os";

const scale = Number(process.argv[3]);
const jobs = JSON.parse(readFileSync(process.argv[2], "utf8")).filter(
  (job) => (job.scale ?? 1) === scale,
);
const home = mkdtempSync(`${homedir()}/snap/firefox/common/icon-tool-`);
for (const part of [
  "out",
  "src",
  "fonts",
  "armorer.css",
])
  cpSync(part, `${home}/w/${part}`, {
    recursive: true,
  });
mkdirSync(`${home}/p`);
writeFileSync(
  `${home}/p/user.js`,
  `user_pref("layout.css.devPixelsPerPx", "${scale}");\n`,
);
const fox = spawn(
  "firefox",
  [
    "--headless",
    "--no-remote",
    "--profile",
    `${home}/p`,
    "--remote-debugging-port=0",
  ],
  {
    stdio: [
      "ignore",
      "ignore",
      "pipe",
    ],
  },
);
const gone = new Promise((r) => fox.on("exit", r));
const address = await new Promise((ok, no) => {
  let text = "";
  const late = setTimeout(() => no(new Error("firefox did not start")), 40000);
  fox.stderr.on("data", (d) => {
    text += d;
    const m = text.match(/WebDriver BiDi listening on (ws:\/\/\S+)/);
    if (m) {
      clearTimeout(late);
      ok(m[1]);
    }
  });
});
const ws = new WebSocket(`${address}/session`);
await new Promise((r) =>
  ws.addEventListener("open", r, {
    once: true,
  }),
);
let id = 0;
const wait = new Map();
ws.addEventListener("message", (e) => {
  const m = JSON.parse(e.data);
  if (m.id) {
    wait.get(m.id)(m);
    wait.delete(m.id);
  }
});
const send = (method, params = {}) =>
  new Promise((ok, no) => {
    const i = ++id;
    wait.set(i, (m) =>
      m.type === "error"
        ? no(new Error(`${method}: ${m.message}`))
        : ok(m.result),
    );
    ws.send(
      JSON.stringify({
        id: i,
        method,
        params,
      }),
    );
  });
try {
  await send("session.new", {
    capabilities: {},
  });
  const { context } = await send("browsingContext.create", {
    type: "tab",
  });
  const run = async (expression) => {
    const r = await send("script.evaluate", {
      awaitPromise: true,
      expression,
      target: {
        context,
      },
    });
    if (r.type === "exception") throw new Error(r.exceptionDetails.text);
    return r.result.value;
  };
  for (const job of jobs) {
    await send("browsingContext.setViewport", {
      context,
      viewport: {
        height: job.h ?? 900,
        width: job.w ?? 1440,
      },
    });
    await send("browsingContext.navigate", {
      context,
      url: `file://${home}/w/${job.page}`,
      wait: "complete",
    });
    for (const [key, value] of Object.entries(job.data ?? {}))
      await run(
        `document.documentElement.dataset[${JSON.stringify(key)}] = ${JSON.stringify(value)}; 1`,
      );
    if ((await run("devicePixelRatio")) !== scale)
      throw new Error("the scale of the browser is not the one asked");
    await run(
      "document.fonts.ready.then(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(1)))))",
    );
    if (job.probe) {
      const probe = readFileSync(job.probe, "utf8").trim().replace(/;$/, "");
      writeFileSync(
        job.out,
        `${await run(`Promise.resolve((${probe})()).then((v) => JSON.stringify(v, null, 1))`)}\n`,
      );
    } else {
      const { data } = await send("browsingContext.captureScreenshot", {
        context,
        origin: "viewport",
      });
      writeFileSync(job.out, Buffer.from(data, "base64"));
    }
  }
  console.log(`firefox at scale ${scale}: ${jobs.length} jobs`);
} finally {
  fox.kill();
  await gone;
  await new Promise((r) => setTimeout(r, 300));
  rmSync(home, {
    force: true,
    maxRetries: 8,
    recursive: true,
    retryDelay: 150,
  });
}
