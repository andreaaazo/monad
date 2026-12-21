// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";

const page = (
  await (await fetch("http://127.0.0.1:9336/json/list")).json()
).find((t) => t.type === "page");
const ws = new WebSocket(page.webSocketDebuggerUrl);
await new Promise((r) =>
  ws.addEventListener("open", r, {
    once: true,
  }),
);
let id = 0;
const wait = new Map();
ws.addEventListener("message", (e) => {
  const m = JSON.parse(e.data);
  if (m.id && wait.has(m.id)) {
    wait.get(m.id)(m);
    wait.delete(m.id);
  }
});
const send = (method, params = {}) =>
  new Promise((res, rej) => {
    const i = ++id;
    wait.set(i, (m) =>
      m.error ? rej(new Error(m.error.message)) : res(m.result),
    );
    ws.send(
      JSON.stringify({
        id: i,
        method,
        params,
      }),
    );
  });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
await send("Page.enable");
await send("Emulation.setDeviceMetricsOverride", {
  deviceScaleFactor: 1,
  height: 900,
  mobile: false,
  width: 1440,
});
await send("Emulation.setEmulatedMedia", {
  features: [
    {
      name: "prefers-color-scheme",
      value: "light",
    },
    {
      name: "forced-colors",
      value: "active",
    },
  ],
});
const base = new URL("../../armorer-system2/pages/", import.meta.url).pathname,
  out = new URL("../crit3/", import.meta.url).pathname;
for (const f of [
  "inuse",
  "node",
]) {
  await send("Page.navigate", {
    url: `file://${base}${f}.html#light`,
  });
  await sleep(900);
  await send("Page.reload");
  await sleep(1300);
  writeFileSync(
    `${out}forced-before-${f}.png`,
    Buffer.from(
      (
        await send("Page.captureScreenshot", {
          format: "png",
        })
      ).data,
      "base64",
    ),
  );
}
ws.close();
console.log("ok");
