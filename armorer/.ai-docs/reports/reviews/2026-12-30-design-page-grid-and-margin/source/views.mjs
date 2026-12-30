// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import { spawn } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { argv, stdout } from "node:process";
import { setTimeout as wait } from "node:timers/promises";

const [, , chrome, armorer, out, text = "16", bar = ""] = argv;
const height = 860;
const patience = 20;
const widths = [
  768,
  896,
  960,
  1024,
  1080,
  1199,
  1200,
  1440,
  1792,
  1920,
];
const heads = [
  "System",
  "Median",
  "Lowest",
  "Highest",
  "Spread",
  "Boots",
];
const rows = [
  [
    "monados",
    "7.34 s",
    "7.31 s",
    "7.40 s",
    "0.09 s",
    "3",
  ],
  [
    "NixOS default",
    "15.00 s",
    "14.92 s",
    "15.11 s",
    "0.19 s",
    "3",
  ],
];

const page = readFileSync(join(armorer, "docs/web.md"), "utf8")
  .match(/```html\n(<!doctype html>.*?)```/su)[1]
  .replaceAll('href="', `href="file://${armorer}/`);
const example = readFileSync(join(armorer, "docs/web.md"), "utf8").match(
  /```css\n(@media screen[^`]*--page-[^`]*)```/u,
)[1];
const pair = page.match(
  /<div class="result type-proof">.*?<\/div>\s*<div>.*?<\/div>\s*<\/div>/su,
)[0];
const table = (style) =>
  `<table style="${style}"><tr>${heads
    .map(
      (name, column) =>
        `<th class="type-label${column ? " figures" : ""}">${name}</th>`,
    )
    .join("")}</tr>${rows
    .map(
      ([name, ...values]) =>
        `<tr><th class="type-label" scope="row">${name}</th>${values
          .map(
            (value) =>
              `<td class="type-data">${value.replace(" ", "&nbsp;")}</td>`,
          )
          .join("")}</tr>`,
    )
    .join("")}</table>`;
const views = {
  "a table at the margin": page.replace(
    /<table>.*?<\/table>/su,
    table("margin-inline-start: 0"),
  ),
  "a table on the line": page.replace(/<table>.*?<\/table>/su, table("")),
  "a value of your own": page
    .replace("</head>", `<style>${example}</style></head>`)
    .replace(pair, `<section data-context="product">${pair}</section>`),
  product: page.replace(
    '<body class="',
    '<body data-context="product" class="',
  ),
};
const folder = mkdtempSync(join(tmpdir(), "page-"));

const child = spawn(
  chrome,
  [
    "--headless",
    "--no-sandbox",
    ...(bar
      ? []
      : [
          "--hide-scrollbars",
        ]),
    `--blink-settings=defaultFontSize=${text}`,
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
  const title = document.querySelector("h1");
  const { height, width } = title.getBoundingClientRect();
  const { clientWidth, scrollWidth } = document.documentElement;
  return {
    column: value.getBoundingClientRect().width,
    lines: Math.round(height / Number.parseFloat(getComputedStyle(title).lineHeight)),
    over: scrollWidth - clientWidth,
    proof: proof.getBoundingClientRect().width,
    title: width,
  };
})()`;

for (const [view, content] of Object.entries(views)) {
  const address = join(folder, `${view.replaceAll(" ", "-")}.html`);
  writeFileSync(address, content);
  await send(
    "Page.navigate",
    {
      url: `file://${address}`,
    },
    sessionId,
  );
  while (
    !(await run(
      `document.readyState === "complete" && location.pathname === ${JSON.stringify(address)}`,
    ))
  ) {
    await wait(patience);
  }
  await run("document.fonts.ready.then(() => true)");
  for (const width of widths) {
    await size(width);
    stdout.write(`${view}, ${width}: ${JSON.stringify(await run(measured))}\n`);
    const { data } = await send("Page.captureScreenshot", {}, sessionId);
    writeFileSync(
      join(out, `${view.replaceAll(" ", "-")}-${width}.png`),
      Buffer.from(data, "base64"),
    );
  }
}
socket.close();
child.kill();
