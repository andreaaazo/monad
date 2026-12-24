// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";
import { createServer } from "node:http";
import path from "node:path";
import { fileURLToPath } from "node:url";

const { chromium } = await import(
  path.resolve(process.env.PLAYWRIGHT, "index.mjs")
);
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const out = process.argv[2];
const T = {
  ".css": "text/css",
  ".html": "text/html",
  ".js": "text/javascript",
  ".json": "application/json",
  ".png": "image/png",
  ".ttf": "font/ttf",
  ".woff2": "font/woff2",
};
const s = createServer((q, r) => {
  const f = path.join(
    root,
    path.normalize(new URL(q.url, "http://x").pathname),
  );
  fs.readFile(f, (e, b) => {
    r.writeHead(e ? 404 : 200, {
      "content-type": T[path.extname(f)] ?? "application/octet-stream",
    });
    r.end(e ? "" : b);
  });
});
await new Promise((k) => s.listen(0, "127.0.0.1", k));
const base = `http://127.0.0.1:${s.address().port}/kit/pages/`;
const b = await chromium.launch({
  args: [
    "--use-angle=swiftshader",
    "--enable-unsafe-swiftshader",
    "--hide-scrollbars",
  ],
  executablePath: process.env.CHROMIUM ?? "/snap/bin/chromium",
});
const open = async (pg, r, w = 1440, h = 900, x = "") => {
  const p = await b.newPage({
    viewport: {
      height: h,
      width: w,
    },
  });
  await p.goto(`${base}${pg}.html?route=${r}&theme=light${x}`);
  await p.waitForSelector("html[data-ready]", {
    state: "attached",
  });
  await p.evaluate(() => document.fonts.ready);
  return p;
};
const hold = () => {
  window.held = [];
  const o = Element.prototype.animate;
  Element.prototype.animate = function (...g) {
    const m = o.apply(this, g);
    m.pause();
    m.currentTime = 0;
    window.held.push(m);
    return m;
  };
};
const bars = () =>
  [
    ...document.querySelectorAll(".passing"),
  ].map((e) => +e.getBoundingClientRect().left.toFixed(1));
const rows = () =>
  [
    ...document.querySelectorAll(".run"),
  ].map((e) =>
    [
      e.dataset.run,
      Math.round(e.getBoundingClientRect().top),
      Math.round(e.querySelector(".node")?.getBoundingClientRect().top ?? -1),
    ].join(":"),
  );
const pick = (n) => document.querySelector(`[data-run="${n}"] input`).click();
for (const w of [
  1440,
  390,
]) {
  let p = await open("product", "A", w, w == 390 ? 844 : 900, "&pace=100000");
  await p.evaluate(hold);
  await p.evaluate(pick, "network");
  console.log("A choose", w, "first", await p.evaluate(bars));
  await p.evaluate(() => window.held.forEach((a) => a.finish()));
  console.log("   rest", await p.evaluate(bars));
  await p.close();
}
{
  let p = await open("product", "A", 1440, 900, "&pace=700");
  await p.evaluate(pick, "memory");
  await p.waitForTimeout(400);
  console.log("A fail: lines during wait", await p.evaluate(bars));
  await p.evaluate(hold);
  await p.waitForSelector(
    '[data-run="memory"] [data-part="failed"]:not([hidden])',
  );
  console.log("   first frame of failure", await p.evaluate(bars));
  await p.close();
}
for (const n of [
  "network",
  "memory",
  "disks",
]) {
  let p = await open("product", "B", 1440, 900, "&pace=100000");
  console.log("B before", n, await p.evaluate(rows));
  await p.evaluate(hold);
  await p.evaluate(pick, n);
  for (const t of [
    0,
    85,
    165,
    240,
  ]) {
    await p.evaluate(
      (t) => window.held.forEach((a) => (a.currentTime = Math.min(t, 239.99))),
      t,
    );
    if (t == 240)
      await p.evaluate(() => window.held.forEach((a) => a.finish()));
    console.log("  ", t, await p.evaluate(rows));
  }
  await p.close();
}
for (const r of [
  "A",
  "B",
  "C",
]) {
  for (const [w, h] of [
    [
      390,
      844,
    ],
  ]) {
    let p = await open("product", r, w, h, "&pace=100000");
    await p.evaluate(hold);
    await p.evaluate(pick, "disks");
    await p.waitForTimeout(100);
    await p.screenshot({
      path: `${out}/phone-choose-${r}.png`,
    });
    await p.close();
  }
  for (const pg of [
    "product",
    "evidence",
  ]) {
    let p = await open(pg, r);
    const a = await p.screenshot();
    await p.waitForTimeout(2500);
    const c = await p.screenshot();
    console.log("rest", r, pg, Buffer.compare(a, c) === 0);
    await p.close();
  }
  let p = await open("brand", r);
  const x = await p.evaluate(() => {
    const v = () => !document.querySelector(".last").hidden;
    const was = v();
    dispatchEvent(
      new KeyboardEvent("keydown", {
        key: "a",
      }),
    );
    return [
      was,
      v(),
    ];
  });
  console.log("signature key", r, x);
  await p.close();
  p = await open("brand", r, 1440, 900, "&motion=reduced");
  console.log(
    "reduced signature last at once",
    r,
    await p.evaluate(() => !document.querySelector(".last").hidden),
  );
  await p.close();
  p = await open("product", r, 1440, 900);
  await p.evaluate(() => document.querySelector("[data-ask]").click());
  await p.waitForTimeout(500);
  await p.screenshot({
    path: `${out}/dialog-${r}.png`,
  });
  await p.close();
}
await b.close();
s.close();
