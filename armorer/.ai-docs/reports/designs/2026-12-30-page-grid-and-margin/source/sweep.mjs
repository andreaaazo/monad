// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import { spawn } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { argv, stdout } from "node:process";
import { setTimeout as wait } from "node:timers/promises";

const [, , chrome, armorer, out, widths = "", added = ""] = argv;
const narrowest = 320;
const widest = 1920;
const height = 620;
const shift = 2;
const patience = 20;

const page = readFileSync(join(armorer, "docs/web.md"), "utf8")
  .match(/```html\n(<!doctype html>.*?)```/su)[1]
  .replaceAll('href="', `href="file://${armorer}/`)
  .replace("</head>", `<style>${added}</style></head>`);
const address = join(mkdtempSync(join(tmpdir(), "page-")), "page.html");
writeFileSync(address, page);

const child = spawn(
  chrome,
  [
    "--headless",
    "--no-sandbox",
    "--hide-scrollbars",
    "--allow-file-access-from-files",
    "--remote-debugging-port=0",
    `--user-data-dir=${mkdtempSync(join(tmpdir(), "profile-"))}`,
  ],
  {
    stdio: [
      "ignore",
      "ignore",
      "pipe",
    ],
  },
);
const found = await new Promise((resolve) => {
  let said = "";
  child.stderr.on("data", (chunk) => {
    said += chunk;
    const [socket] = said.match(/ws:\S+/u) ?? [];
    if (socket) {
      resolve(socket);
    }
  });
});
const socket = new WebSocket(found);
await new Promise((resolve) => {
  socket.addEventListener("open", resolve);
});

const waiting = new Map();
socket.addEventListener("message", ({ data }) => {
  const { id, result } = JSON.parse(data);
  waiting.get(id)?.(result);
});
const send = (method, params, sessionId) =>
  new Promise((resolve) => {
    const id = waiting.size + 1;
    waiting.set(id, resolve);
    socket.send(
      JSON.stringify({
        id,
        method,
        params,
        sessionId,
      }),
    );
  });
const { targetId } = await send("Target.createTarget", {
  url: "about:blank",
});
const { sessionId } = await send("Target.attachToTarget", {
  flatten: true,
  targetId,
});
const run = async (expression) => {
  const { result } = await send(
    "Runtime.evaluate",
    {
      awaitPromise: true,
      expression,
      returnByValue: true,
    },
    sessionId,
  );
  return result.value;
};
const size = (width) =>
  send(
    "Emulation.setDeviceMetricsOverride",
    {
      deviceScaleFactor: 1,
      height,
      mobile: false,
      width,
    },
    sessionId,
  );

const measured = `(() => {
  const [value, proof] = document.querySelector(".result").children;
  const { left, width } = proof.getBoundingClientRect();
  return {
    column: value.getBoundingClientRect().width,
    left,
    margin: Number.parseFloat(getComputedStyle(document.body).paddingLeft),
    over: document.documentElement.scrollWidth - innerWidth,
    proof: width,
  };
})()`;

await send(
  "Page.navigate",
  {
    url: `file://${address}`,
  },
  sessionId,
);
while (
  !(await run(
    "document.readyState === 'complete' && Boolean(document.querySelector('.result'))",
  ))
) {
  await wait(patience);
}
await run("document.fonts.ready.then(() => true)");

let before = null;
for (let width = narrowest; width <= widest; width += 1) {
  await size(width);
  const now = await run(measured);
  if (before) {
    if (now.proof < before.proof || now.margin < before.margin) {
      stdout.write(`${width}: the proof or the margin is narrower\n`);
    }
    if (Math.abs(now.left - before.left) > shift) {
      stdout.write(
        `${width}: the text moves by ${(now.left - before.left).toFixed(1)} px\n`,
      );
    }
  }
  if (now.over > 0) {
    stdout.write(`${width}: the page is ${now.over} px too wide\n`);
  }
  if (widths.split(",").includes(String(width))) {
    stdout.write(`${width}: ${JSON.stringify(now)}\n`);
    const { data } = await send("Page.captureScreenshot", {}, sessionId);
    writeFileSync(join(out, `${width}.png`), Buffer.from(data, "base64"));
  }
  before = now;
}
socket.close();
child.kill();
