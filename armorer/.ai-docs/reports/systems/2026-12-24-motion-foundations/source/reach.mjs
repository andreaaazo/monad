// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import { at, choose, click, each, end, hold, open, see } from "./lab.mjs";

fs.mkdirSync("out/reach", {
  recursive: true,
});
fs.mkdirSync("out/fade", {
  recursive: true,
});
const REACH = {
  14: [
    4,
    9,
    14,
  ],
  20: [
    6,
    12,
    20,
  ],
  28: [
    8,
    17,
    28,
  ],
  42: [
    12,
    25,
    42,
  ],
};
const cases = [
  ...Object.entries(REACH).map(([far, s]) => ({
    css: `:root,[data-context]{${s.map((v, i) => `--motion-line-start-${i + 1}:${v}px`).join(";")}}`,
    far,
  })),
  ...[
    60,
    100,
    160,
  ].map((ms) => ({
    css: `:root,[data-context]{--motion-fade-duration:${ms}ms}`,
    ms,
  })),
];
await each(cases, async ({ far, ms, css }) => {
  const page = await open({
    css,
    page: far ? "product" : "evidence",
    theme: "light",
  });
  if (!far) await see(page, "[data-note]", 0.4);
  await hold(page);
  await (far ? choose(page, "network") : click(page, "[data-note]"));
  for (const t of [
    0,
    17,
    33,
    50,
    67,
    83,
    100,
    117,
    133,
    150,
    167,
  ]) {
    await at(page, t);
    await page.screenshot({
      path: far ? `out/reach/${far}-${t}.png` : `out/fade/${ms}-${t}.png`,
    });
  }
  await page.close();
});
await end();
