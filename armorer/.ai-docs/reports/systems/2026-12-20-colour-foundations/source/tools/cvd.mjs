// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";

const base = "http://127.0.0.1:9333";
const targets = await (await fetch(base + "/json/list")).json();
const page = targets.find((t) => t.type === "page");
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
      m.error ? rej(new Error(method + ": " + m.error.message)) : res(m.result),
    );
    ws.send(
      JSON.stringify({
        id: i,
        method,
        params,
      }),
    );
  });
await send("Page.enable");
await send("Emulation.setDeviceMetricsOverride", {
  deviceScaleFactor: 1,
  height: 900,
  mobile: false,
  width: 1440,
});
const dir = new URL("../work/cvd/", import.meta.url).pathname;
for (const view of [
  "light",
  "dark",
]) {
  await send("Page.navigate", {
    url: `file://${new URL("../pages/inuse.html", import.meta.url).pathname}#${view}`,
  });
  await new Promise((r) => setTimeout(r, 1500));
  await send("Page.reload");
  await new Promise((r) => setTimeout(r, 1500));
  for (const type of [
    "none",
    "protanopia",
    "deuteranopia",
    "tritanopia",
    "achromatopsia",
  ]) {
    await send("Emulation.setEmulatedVisionDeficiency", {
      type,
    });
    await new Promise((r) => setTimeout(r, 400));
    const { data } = await send("Page.captureScreenshot", {
      format: "png",
    });
    writeFileSync(`${dir}${view}-${type}.png`, Buffer.from(data, "base64"));
  }
}
ws.close();
console.log("done");
