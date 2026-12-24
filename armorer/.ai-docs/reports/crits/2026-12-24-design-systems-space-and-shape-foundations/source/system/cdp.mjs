// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { spawn } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
export const base = path.resolve(import.meta.dirname, "..");
export async function start(port, extra = []) {
  const c = spawn(
    "/snap/bin/chromium",
    [
      "--headless=new",
      "--disable-gpu",
      "--hide-scrollbars",
      "--no-first-run",
      "--allow-file-access-from-files",
      `--remote-debugging-port=${port}`,
      `--user-data-dir=${base}/profile-${port}`,
      ...extra,
      "about:blank",
    ],
    {
      stdio: "ignore",
    },
  );
  for (let i = 0; i < 80; i++) {
    try {
      await fetch(`http://127.0.0.1:${port}/json/version`);
      break;
    } catch {
      await new Promise((r) => setTimeout(r, 200));
    }
  }
  return c;
}
export async function open(
  port,
  page,
  w,
  h,
  { css = "", forced = false, theme } = {},
) {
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
    const d = JSON.parse(e.data);
    if (d.id) {
      wait.get(d.id)(d.result ?? d);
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
  const ev = async (x) => {
    const r = await send("Runtime.evaluate", {
      awaitPromise: true,
      expression: x,
      returnByValue: true,
    });
    if (r.exceptionDetails)
      return "ERR " + r.exceptionDetails.exception?.description?.slice(0, 300);
    return r.result?.value;
  };
  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
  await send("Page.enable");
  await send("Emulation.setDeviceMetricsOverride", {
    deviceScaleFactor: 1,
    height: h,
    mobile: false,
    width: w,
  });
  if (forced)
    await send("Emulation.setEmulatedMedia", {
      features: [
        {
          name: "forced-colors",
          value: "active",
        },
        {
          name: "prefers-color-scheme",
          value: "light",
        },
      ],
    });
  await send("Page.navigate", {
    url: `file://${base}/${page}`,
  });
  await sleep(700);
  await ev(
    `(async()=>{const s=document.createElement('style');s.textContent=${JSON.stringify(css)};document.head.append(s);${theme ? `document.documentElement.dataset.theme='${theme}';` : ""}await document.fonts.ready;await new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)));return 1})()`,
  );
  const key = async (k, code, vk, mod = 0) => {
    await send("Input.dispatchKeyEvent", {
      code,
      key: k,
      modifiers: mod,
      text: k === "Enter" ? "\r" : undefined,
      type: "keyDown",
      windowsVirtualKeyCode: vk,
    });
    await send("Input.dispatchKeyEvent", {
      code,
      key: k,
      modifiers: mod,
      type: "keyUp",
      windowsVirtualKeyCode: vk,
    });
    await sleep(80);
  };
  const move = (x, y) =>
    send("Input.dispatchMouseEvent", {
      type: "mouseMoved",
      x,
      y,
    });
  const click = async (x, y) => {
    await move(x, y);
    await send("Input.dispatchMouseEvent", {
      button: "left",
      clickCount: 1,
      type: "mousePressed",
      x,
      y,
    });
    await send("Input.dispatchMouseEvent", {
      button: "left",
      clickCount: 1,
      type: "mouseReleased",
      x,
      y,
    });
    await sleep(200);
  };
  const shot = async (f) => {
    const s = await send("Page.captureScreenshot", {
      captureBeyondViewport: false,
      format: "png",
    });
    fs.writeFileSync(f, Buffer.from(s.data, "base64"));
  };
  return {
    click,
    ev,
    key,
    move,
    send,
    shot,
    sleep,
  };
}
