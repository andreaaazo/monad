// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { execFileSync, spawn } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";

export const sleep = (ms) => new Promise((done) => setTimeout(done, ms));

export async function browser({ bars = false, text = 16 } = {}) {
  const program = execFileSync(
    "mise",
    [
      "which",
      "chrome-headless-shell",
    ],
    {
      cwd: process.env.ARMORER,
      encoding: "utf8",
    },
  ).trim();
  const profile = fs.mkdtempSync(
    path.join(
      process.env.CLAUDE_JOB_DIR
        ? `${process.env.CLAUDE_JOB_DIR}/tmp`
        : os.tmpdir(),
      "shoot-",
    ),
  );
  const chrome = spawn(
    program,
    [
      "--headless",
      "--disable-gpu",
      "--no-sandbox",
      "--host-resolver-rules=MAP * ~NOTFOUND",
      ...(bars
        ? []
        : [
            "--hide-scrollbars",
          ]),
      "--no-first-run",
      "--allow-file-access-from-files",
      "--force-color-profile=srgb",
      `--blink-settings=defaultFontSize=${text},defaultFixedFontSize=${text},primaryHoverType=2,availableHoverTypes=2,primaryPointerType=4,availablePointerTypes=4`,
      "--remote-debugging-port=0",
      `--user-data-dir=${profile}`,
      "about:blank",
    ],
    {
      stdio: "ignore",
    },
  );
  process.once("exit", () => chrome.kill());
  for (const sign of [
    "SIGINT",
    "SIGTERM",
  ])
    process.once(sign, () => process.exit(1));
  let port = "";
  for (let turn = 0; !port; turn += 1) {
    if (turn > 100) throw new Error("the browser gives no port");
    await sleep(100);
    const said = path.join(profile, "DevToolsActivePort");
    if (fs.existsSync(said))
      port = fs.readFileSync(said, "utf8").split("\n")[0];
  }
  const page = async ({
    width = 1440,
    height = 900,
    dpr = 1,
    theme = "light",
    forced = false,
    touch = false,
  } = {}) => {
    const tab = await (
      await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, {
        method: "PUT",
      })
    ).json();
    const socket = new WebSocket(tab.webSocketDebuggerUrl);
    await new Promise((done) => {
      socket.onopen = done;
    });
    let last = 0;
    const waiting = new Map();
    socket.onmessage = ({ data }) => {
      const answer = JSON.parse(data);
      if (!answer.id) return;
      const [done, fail] = waiting.get(answer.id);
      waiting.delete(answer.id);
      if (answer.error) fail(new Error(answer.error.message));
      else done(answer.result);
    };
    const send = (method, params = {}) =>
      new Promise((done, fail) => {
        last += 1;
        waiting.set(last, [
          done,
          fail,
        ]);
        socket.send(
          JSON.stringify({
            id: last,
            method,
            params,
          }),
        );
      });
    const size = (w, h, scale = dpr) =>
      send("Emulation.setDeviceMetricsOverride", {
        deviceScaleFactor: scale,
        height: h,
        mobile: false,
        width: w,
      });
    await send("Page.enable");
    await size(width, height);
    await send("Emulation.setEmulatedMedia", {
      features: [
        {
          name: "prefers-color-scheme",
          value: theme,
        },
        {
          name: "forced-colors",
          value: forced ? "active" : "none",
        },
      ],
    });
    if (touch)
      await send("Emulation.setTouchEmulationEnabled", {
        enabled: true,
      });
    const evaluate = async (expression) => {
      const answer = await send("Runtime.evaluate", {
        awaitPromise: true,
        expression,
        returnByValue: true,
      });
      if (answer.exceptionDetails)
        throw new Error(
          answer.exceptionDetails.exception?.description ??
            answer.exceptionDetails.text,
        );
      return answer.result.value;
    };
    return {
      close: () => fetch(`http://127.0.0.1:${port}/json/close/${tab.id}`),
      evaluate,
      open: async (address) => {
        const loaded = new Promise((done) => {
          const before = socket.onmessage;
          socket.onmessage = (event) => {
            if (JSON.parse(event.data).method === "Page.loadEventFired") {
              socket.onmessage = before;
              done();
            } else before(event);
          };
        });
        await send("Page.navigate", {
          url: address,
        });
        await loaded;
        await evaluate("document.fonts.ready.then(() => true)");
      },
      send,
      shot: async (file, { whole = false, clip } = {}) => {
        const params = {
          format: "png",
        };
        if (whole) {
          const tall = await evaluate(
            "Math.ceil(document.documentElement.getBoundingClientRect().height)",
          );
          await size(width, Math.max(tall, 1));
          await evaluate(
            "new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(() => done(true))))",
          );
        }
        if (clip)
          params.clip = {
            scale: 1,
            ...clip,
          };
        const { data } = await send("Page.captureScreenshot", params);
        if (whole) await size(width, height);
        const bytes = Buffer.from(data, "base64");
        if (file) fs.writeFileSync(file, bytes);
        return bytes;
      },
      size,
    };
  };
  return {
    close: async () => {
      const gone = new Promise((done) => chrome.once("exit", done));
      chrome.kill();
      await gone;
      fs.rmSync(profile, {
        force: true,
        maxRetries: 5,
        recursive: true,
        retryDelay: 100,
      });
    },
    page,
  };
}
