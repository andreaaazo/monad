// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import { at, click, each, end, hold, open } from "./lab.mjs";

const out = process.argv[2];
fs.mkdirSync(out, {
  recursive: true,
});
const ACTS = {
  add: async (page) => {
    await page.fill("#commit", "dca72a4411ff");
    await click(page, "[data-add]");
  },
  menu: (page) => click(page, "[data-sort]"),
  note: (page) => click(page, "[data-note]"),
  wrong: (page) => click(page, "[data-add]"),
};
const cases = [];
for (const act of Object.keys(ACTS))
  for (const [size, w, h, scale] of [
    [
      "wide",
      1440,
      900,
      1,
    ],
    [
      "phone",
      390,
      844,
      2,
    ],
  ])
    for (const motion of [
      "full",
      "reduced",
    ])
      cases.push({
        act,
        h,
        motion,
        scale,
        size,
        w,
      });
const found = await each(cases, async ({ act, size, w, h, scale, motion }) => {
  const page = await open({
    h,
    motion,
    page: "add",
    scale,
    theme: act === "menu" || act === "wrong" ? "dark" : "light",
    w,
  });
  await hold(page);
  await ACTS[act](page);
  const many = await page.evaluate(() =>
    window.held.map((a) => a.effect.getComputedTiming().endTime),
  );
  for (const t of [
    0,
    33,
    240,
  ]) {
    await at(page, t);
    await page.screenshot({
      fullPage: size === "phone",
      path: `${out}/${act}-${size}-${motion}-${t}.png`,
    });
  }
  await page.close();
  return {
    act,
    many,
    motion,
    size,
  };
});
for (const one of found) console.log(JSON.stringify(one));
await end();
