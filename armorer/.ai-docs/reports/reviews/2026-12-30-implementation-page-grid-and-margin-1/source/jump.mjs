// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// node jump.mjs <chrome> <the folder armorer> <a scratch folder> none|own|query
// Draws the page to copy at each pixel from 320 to 1920, as it is, with a column of 25 rem of a
// product, or with that column inside the query of a wide window. Prints where the text moves by over
// 8 px from one pixel to the next, and where the proof gets narrower.
import { spawn } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const start = async (chrome, profiles, flags = []) => {
  const child = spawn(
    chrome,
    [
      "--headless",
      "--no-sandbox",
      "--remote-debugging-port=0",
      `--user-data-dir=${mkdtempSync(join(profiles, "p"))}`,
      "--allow-file-access-from-files",
      ...flags,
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
  const address = await new Promise((resolve) => {
    let said = "";
    child.stderr.on("data", (c) => {
      said += c;
      const f = said.match(/ws:\S+/);
      if (f) resolve(f[0]);
    });
  });
  const socket = new WebSocket(address);
  await new Promise((resolve) => {
    socket.onopen = resolve;
  });
  const waiting = new Map();
  const events = [];
  let last = 0;
  socket.onmessage = ({ data }) => {
    const m = JSON.parse(data);
    if (m.id) waiting.get(m.id)?.(m);
    else events.push(m);
  };
  const send = (method, params = {}, sessionId) =>
    new Promise((resolve, reject) => {
      waiting.set(++last, (m) =>
        m.error
          ? reject(new Error(`${method}: ${m.error.message}`))
          : resolve(m.result),
      );
      socket.send(
        JSON.stringify({
          id: last,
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
  const call = (m, p) => send(m, p, sessionId);
  await call("Page.enable");
  await call("Runtime.enable");
  const run = async (expression) => {
    const { result, exceptionDetails } = await call("Runtime.evaluate", {
      awaitPromise: true,
      expression,
      returnByValue: true,
    });
    if (exceptionDetails)
      throw new Error(
        exceptionDetails.exception?.description ?? exceptionDetails.text,
      );
    return result.value;
  };
  const size = (width, height = 900) =>
    call("Emulation.setDeviceMetricsOverride", {
      deviceScaleFactor: 1,
      height,
      mobile: false,
      width,
    });
  const open = async (url) => {
    await call("Page.navigate", {
      url,
    });
    for (;;) {
      if (
        await run(
          "document.readyState === 'complete' && location.href !== 'about:blank'",
        )
      )
        break;
      await new Promise((r) => setTimeout(r, 20));
    }
    await run("document.fonts.ready.then(() => 1)");
  };
  return {
    call,
    open,
    run,
    size,
    stop: () => {
      socket.close();
      child.kill();
    },
  };
};
const [chrome, armorer, scratch, how] = process.argv.slice(2);
const doc = readFileSync(`${armorer}/docs/web.md`, "utf8");
const page = doc
  .match(/```html\n(<!doctype html>.*?)```/su)[1]
  .replaceAll('href="', `href="file://${armorer}/`);
const plain = ":root, [data-context] { --page-claims: 25rem }";
const css =
  how === "query"
    ? `@media screen and (width >= 75rem) { ${plain} }`
    : how === "own"
      ? plain
      : "";
const f = `${scratch}/jump-${how}.html`;
writeFileSync(f, page.replace("</head>", `<style>${css}</style></head>`));
const b = await start(chrome, scratch, [
  "--hide-scrollbars",
]);
await b.size(320);
await b.open(`file://${f}`);
const rows = [];
for (let w = 320; w <= 1920; w += 1) {
  await b.size(w, 2000);
  rows.push([
    w,
    ...(await b.run(
      "(() => { const v = document.querySelector('.value').getBoundingClientRect(); const p = document.querySelector('.result').lastElementChild.getBoundingClientRect(); const m = document.body.getBoundingClientRect(); return [v.width, p.left - parseFloat(getComputedStyle(document.body).paddingLeft || 0), p.width, p.left]; })()",
    )),
  ]);
}
b.stop();
const jumps = rows.slice(1).flatMap((r, i) =>
  Math.abs(r[4] - rows[i][4]) > 8
    ? [
        `${rows[i][0]}→${r[0]}: text from ${rows[i][4]} to ${r[4]}, column ${rows[i][1]}→${r[1]}`,
      ]
    : [],
);
const narrower = rows.slice(1).flatMap((r, i) =>
  r[3] < rows[i][3] - 0.01
    ? [
        `${r[0]}: proof ${rows[i][3]}→${r[3]}`,
      ]
    : [],
);
console.log(
  how,
  "jumps:",
  jumps.join("; ") || "none",
  "| proof narrower:",
  narrower.join("; ") || "never",
);
