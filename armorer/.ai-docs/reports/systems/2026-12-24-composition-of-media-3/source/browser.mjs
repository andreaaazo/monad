// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// One headless Chromium, driven through its DevTools protocol.
import { spawn } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { homedir } from "node:os";

export const open = async () => {
  const profile = mkdtempSync(`${homedir()}/snap/chromium/common/composition-`);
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
  const port = await new Promise((resolve, reject) => {
    let said = "";
    const late = setTimeout(
      () => reject(new Error("chromium did not start")),
      40000,
    );
    chrome.stderr.on("data", (data) => {
      said += data;
      const found = said.match(/ws:\/\/127\.0\.0\.1:(\d+)/);
      if (found) {
        clearTimeout(late);
        resolve(found[1]);
      }
    });
  });
  const answer = await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, {
    method: "PUT",
  });
  const socket = new WebSocket((await answer.json()).webSocketDebuggerUrl);
  await new Promise((resolve) =>
    socket.addEventListener("open", resolve, {
      once: true,
    }),
  );
  const waiting = new Map();
  let id = 0;
  socket.addEventListener("message", ({ data }) => {
    const message = JSON.parse(data);
    waiting.get(message.id)?.(message);
    waiting.delete(message.id);
  });
  const send = (method, params = {}) =>
    new Promise((resolve, reject) => {
      id += 1;
      waiting.set(id, (message) =>
        message.error
          ? reject(new Error(`${method}: ${message.error.message}`))
          : resolve(message.result),
      );
      socket.send(
        JSON.stringify({
          id,
          method,
          params,
        }),
      );
    });
  const run = async (expression) => {
    const { exceptionDetails, result } = await send("Runtime.evaluate", {
      awaitPromise: true,
      expression,
      returnByValue: true,
    });
    if (exceptionDetails)
      throw new Error(JSON.stringify(exceptionDetails).slice(0, 600));
    return result.value;
  };
  const load = async (url, width, height, theme) => {
    await send("Emulation.setDeviceMetricsOverride", {
      deviceScaleFactor: 1,
      height,
      mobile: false,
      width,
    });
    await send("Page.enable");
    await send("Page.navigate", {
      url: "about:blank",
    });
    await send("Page.navigate", {
      url,
    });
    for (let turn = 0; turn < 200; turn += 1) {
      await new Promise((resolve) => setTimeout(resolve, 25));
      if (
        (await run("location.href + document.readyState")) === `${url}complete`
      )
        break;
    }
    if (theme)
      await run(
        `document.documentElement.dataset.theme = ${JSON.stringify(theme)}`,
      );
    await run(
      "document.fonts.ready.then(() => new Promise((done) => requestAnimationFrame(() => done(1))))",
    );
  };
  const close = async () => {
    chrome.kill();
    await new Promise((resolve) => chrome.on("exit", resolve));
    // Its helpers may still write there for a moment after it has gone.
    for (let left = 30; left; left -= 1)
      try {
        rmSync(profile, {
          force: true,
          recursive: true,
        });
        return;
      } catch {
        await new Promise((resolve) => setTimeout(resolve, 100));
      }
    process.stderr.write(`left ${profile}\n`);
  };
  return {
    close,
    load,
    run,
    send,
  };
};
