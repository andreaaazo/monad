// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import { spawn } from "node:child_process";
import {
  copyFileSync,
  mkdirSync,
  mkdtempSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { homedir } from "node:os";
import { setTimeout as pause } from "node:timers/promises";

const [folder] = process.argv.slice(2);
const home = mkdtempSync(`${homedir()}/snap/firefox/common/print-`);
mkdirSync(`${home}/profile`);
const fox = spawn(
  "firefox",
  [
    "--headless",
    "--no-remote",
    "--profile",
    `${home}/profile`,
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
const gone = new Promise((done) => fox.on("exit", done));
const address = await new Promise((done, fail) => {
  let said = "";
  const late = setTimeout(
    () => fail(new Error("firefox did not start")),
    40000,
  );
  fox.stderr.on("data", (data) => {
    said += data;
    const found = said.match(/WebDriver BiDi listening on (ws:\/\/\S+)/);
    if (found) {
      clearTimeout(late);
      done(found[1]);
    }
  });
});
const socket = new WebSocket(`${address}/session`);
await new Promise((done) =>
  socket.addEventListener("open", done, {
    once: true,
  }),
);
let count = 0;
const waiting = new Map();
socket.addEventListener("message", ({ data }) => {
  const reply = JSON.parse(data);
  waiting.get(reply.id)?.(reply);
});
const send = (method, params) =>
  new Promise((done, fail) => {
    count += 1;
    waiting.set(count, (reply) =>
      reply.type === "error"
        ? fail(new Error(`${method}: ${reply.message}`))
        : done(reply.result),
    );
    socket.send(
      JSON.stringify({
        id: count,
        method,
        params,
      }),
    );
  });
try {
  const { capabilities } = await send("session.new", {
    capabilities: {},
  });
  console.log(`firefox ${capabilities.browserVersion}`);
  const { context } = await send("browsingContext.create", {
    type: "tab",
  });
  for (const name of [
    "before",
    "after",
  ]) {
    copyFileSync(`${folder}/${name}.html`, `${home}/${name}.html`);
    await send("browsingContext.navigate", {
      context,
      url: `file://${home}/${name}.html`,
      wait: "complete",
    });
    const { data } = await send("browsingContext.print", {
      background: false,
      context,
      margin: {
        bottom: 0.4,
        left: 0.4,
        right: 0.4,
        top: 0.4,
      },
      page: {
        height: 21.2,
        width: 11.6,
      },
    });
    writeFileSync(`${folder}/firefox-${name}.pdf`, Buffer.from(data, "base64"));
  }
} finally {
  fox.kill();
  await gone;
  await pause(300);
  rmSync(home, {
    force: true,
    maxRetries: 8,
    recursive: true,
    retryDelay: 150,
  });
}
