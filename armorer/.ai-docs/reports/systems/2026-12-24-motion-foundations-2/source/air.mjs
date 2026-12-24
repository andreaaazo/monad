// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import { begin, boxes, expect, near, tell } from "./acts.mjs";
import { at, each, end } from "./lab.mjs";

const BARE = `.line, .stay, .round { visibility: hidden !important; }
html, body, .page, main, .cols, .top, ul, li, .said, .answer, [data-context] { background: none !important; border-color: transparent !important; forced-color-adjust: none !important; }`;
const double = ":root { font-size: 200% }";
const ring = (page) => page.keyboard.press("Tab");
const SIZES = [
  {
    name: "1440",
    w: 1440,
  },
  {
    h: 844,
    name: "390",
    scale: 2,
    w: 390,
  },
  {
    css: double,
    h: 1000,
    name: "1440 at 200%",
    w: 1440,
  },
  {
    css: double,
    h: 844,
    name: "390 at 200%",
    scale: 2,
    w: 390,
  },
  {
    forced: true,
    name: "1440, forced colours",
    w: 1440,
  },
];
const NONE = [
  "add, 390 at 200%",
  "remove, 390 at 200%",
];
const PLACES = {
  add: near("[data-runs] li"),
  choose: near('[data-run="disks"]'),
  fail: near('[data-run="memory"]'),
  "note-brand-close": near("[data-note]"),
  remove: near('[data-run="boot"]'),
  restore: near('[data-run="boot"]'),
  wrong: near("#commit"),
};
const out = process.argv[2];
fs.mkdirSync(out, {
  recursive: true,
});
const cases = Object.entries(PLACES).flatMap(([act, reach]) =>
  SIZES.map(({ name, ...options }) => ({
    act,
    name,
    options: {
      ...options,
      reach,
    },
  })),
);
const seen = [];
await each(cases, async ({ act, name, options }) => {
  if (act === "restore")
    options.reach = async (p) => {
      await PLACES.restore(p);
      await ring(p);
    };
  const page = await begin(act, options);
  const scale = options.scale ?? 1;
  const file = `${out}/${act}-${name.replaceAll(/\W+/g, "-")}`;
  const lines = [];
  for (const time of [
    0,
    act.includes("close") || act === "remove" ? 159.99 : 239.99,
  ]) {
    await at(page, time);
    lines.push(...(await boxes(page, ".line")));
    await page.screenshot({
      path: `${file}-${Math.round(time)}.png`,
    });
  }
  await page.addStyleTag({
    content: BARE,
  });
  await page.screenshot({
    path: `${file}-bare.png`,
  });
  await page.close();
  seen.push({
    act,
    file: `${file}-bare.png`,
    lines,
    name,
    scale,
  });
});
fs.writeFileSync(`${out}/air.json`, JSON.stringify(seen));
const found = JSON.parse(
  execFileSync(
    "python3",
    [
      "air.py",
      `${out}/air.json`,
    ],
    {
      encoding: "utf8",
    },
  ),
);
for (const { act, name, count, dirty } of found) {
  console.log(
    `${act}, ${name}: ${count} boxes of lines, ${dirty} touch a glyph`,
  );
  expect(
    `${act}, ${name}: boxes of lines`,
    count,
    NONE.includes(`${act}, ${name}`) ? 0 : 6,
  );
  expect(`${act}, ${name}: ink nearer than 3 px to a line`, dirty, 0);
}
tell(
  "no line nearer than 3 px to a letter, an icon or a ring, read from the pixels",
);
await end();
