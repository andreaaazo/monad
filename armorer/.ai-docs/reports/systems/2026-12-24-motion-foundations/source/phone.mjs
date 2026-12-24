// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import { at, choose, click, each, end, hold, open } from "./lab.mjs";

const out = process.argv[2];
fs.mkdirSync(out, {
  recursive: true,
});
const TIMES = [
  0,
  17,
  33,
  50,
  67,
  100,
  240,
];
const cases = [
  "fit",
  "whole",
].flatMap((way) =>
  [
    "choose",
    "dialog",
  ].map((act) => ({
    act,
    way,
  })),
);
await each(cases, async ({ act, way }) => {
  const page = await open({
    h: 844,
    more:
      way === "whole"
        ? {
            room: "whole",
          }
        : {},
    page: "product",
    scale: 2,
    w: 390,
  });
  await page.evaluate(() => scrollTo(0, 150));
  await hold(page);
  await (act === "choose" ? choose(page, "disks") : click(page, "[data-ask]"));
  for (const t of TIMES) {
    await at(page, t);
    await page.screenshot({
      path: `${out}/${way}-${act}-${String(t).padStart(3, "0")}.png`,
    });
  }
  await page.close();
});
await end();
