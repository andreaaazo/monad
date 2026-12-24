// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import http from "node:http";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.dirname(fileURLToPath(import.meta.url));
const out = process.argv[2];
const T = {
  ".css": "text/css",
  ".html": "text/html",
  ".js": "text/javascript",
  ".json": "application/json",
  ".png": "image/png",
};
const s = http.createServer((q, r) => {
  const f = path.join(
    root,
    decodeURIComponent(new URL(q.url, "http://x").pathname),
  );
  fs.readFile(f, (e, b) => {
    if (e) {
      r.writeHead(404);
      r.end();
    } else {
      r.writeHead(200, {
        "content-type": T[path.extname(f)] ?? "application/octet-stream",
      });
      r.end(b);
    }
  });
});
await new Promise((r) => s.listen(0, "127.0.0.1", r));
const { chromium } = await import(
  path.resolve(process.env.PLAYWRIGHT, "index.mjs")
);
const b = await chromium.launch({
  args: [
    "--use-angle=swiftshader",
    "--enable-unsafe-swiftshader",
  ],
  executablePath: process.env.CHROMIUM ?? "/snap/bin/chromium",
});
const p = await b.newPage({
  viewport: {
    height: 1152,
    width: 2048,
  },
});
p.on("console", (m) => console.log(m.text()));
p.on("pageerror", (e) => console.log("error", e.message));
await p.goto(`http://127.0.0.1:${s.address().port}/lines.html`);
await p.waitForSelector("[data-ready]", {
  state: "attached",
  timeout: 20000,
});
for (const [n, a, w] of [
  [
    0,
    0,
    0,
  ],
  [
    1,
    4 / 7,
    0,
  ],
  [
    2,
    6 / 7,
    0,
  ],
  [
    3,
    1,
    1,
  ],
]) {
  await p.evaluate(
    ([a, w]) => window.go(a, w),
    [
      a,
      w,
    ],
  );
  await p.screenshot({
    path: `${out}/lines-${n}.png`,
  });
}
await b.close();
s.close();
