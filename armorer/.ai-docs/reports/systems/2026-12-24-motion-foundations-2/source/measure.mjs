// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { begin, boxes, expect, tell } from "./acts.mjs";
import { at, each, end } from "./lab.mjs";

const edge = (page, query, side = "left", inner = 0) =>
  page.evaluate(
    ([all, name, more]) => {
      const seen = [
        ...document.querySelectorAll(all),
      ].find((e) => e.checkVisibility());
      return seen.getBoundingClientRect()[name] + more;
    },
    [
      query,
      side,
      inner,
    ],
  );
const margin = (px) =>
  `.page { padding-left: ${px}px !important; padding-right: ${px}px !important; }`;
const ROW = '[data-run="disks"]';
const CASES = [
  [
    "choose",
    {},
    ROW,
    [
      8,
      17,
      28,
    ],
    [
      1,
      1,
      1,
    ],
  ],
  [
    "choose",
    {
      scale: 2,
    },
    ROW,
    [
      8,
      17,
      28,
    ],
    [
      1,
      1,
      1,
    ],
  ],
  [
    "choose",
    {
      h: 844,
      scale: 2,
      w: 390,
    },
    ROW,
    [
      4.5,
      9,
      15,
    ],
    [
      1,
      1,
      1,
    ],
  ],
  [
    "choose",
    {
      h: 844,
      scale: 3,
      w: 390,
    },
    ROW,
    [
      4.33,
      9,
      15,
    ],
    [
      1,
      1,
      1,
    ],
  ],
  [
    "choose",
    {
      css: margin(12),
      h: 844,
      scale: 2,
      w: 390,
    },
    ROW,
    [
      3,
      6.5,
      11,
    ],
    [
      1,
      1,
      1,
    ],
  ],
  [
    "choose",
    {
      css: margin(11),
      h: 844,
      scale: 2,
      w: 390,
    },
    ROW,
    [
      3,
      6,
      10,
    ],
    [
      1,
      1,
      1,
    ],
  ],
  [
    "choose",
    {
      css: margin(10),
      h: 844,
      scale: 2,
      w: 390,
    },
    ROW,
    [],
    [],
  ],
  [
    "choose",
    {
      css: margin(8),
      h: 844,
      scale: 2,
      w: 390,
    },
    ROW,
    [],
    [],
  ],
  [
    "choose",
    {
      css: margin(4),
      h: 844,
      scale: 2,
      w: 390,
    },
    ROW,
    [],
    [],
  ],
  [
    "dialog",
    {},
    "dialog",
    [
      1,
      17,
      28,
    ],
    [
      1,
      4,
      10,
    ],
    1,
  ],
  [
    "dialog",
    {
      h: 844,
      scale: 2,
      w: 390,
    },
    "dialog",
    [
      1,
      13,
      21,
    ],
    [
      1,
      4,
      10,
    ],
    1,
  ],
  [
    "note-brand",
    {},
    ".answer:not([hidden]) .stay",
    [
      8,
      17,
      28,
    ],
    [
      1,
      4,
      10,
    ],
  ],
  [
    "note-evidence",
    {},
    ".answer:not([hidden]) .stay",
    [
      1,
      4,
      10,
    ],
    [
      1,
      4,
      10,
    ],
  ],
  [
    "note-evidence",
    {
      h: 844,
      scale: 2,
      w: 390,
    },
    ".answer:not([hidden]) .stay",
    [
      1,
      4,
      10,
    ],
    [
      1,
      4,
      10,
    ],
  ],
];
await each(CASES, async ([act, options, query, start, last, inner = 0]) => {
  const page = await begin(act, options);
  const what = `${act} ${JSON.stringify(options)}`;
  const from = await edge(page, query, "left", inner);
  const far = async () =>
    (await boxes(page))
      .map(({ left }) => Math.round((from - left) * 100) / 100)
      .sort((a, b) => a - b);
  await at(page, 0);
  expect(`${what}: start`, await far(), start);
  await at(page, 239.999);
  expect(
    `${what}: end`,
    (await far()).map((n) => Math.round(n * 10) / 10),
    last,
  );
  for (const { left, right } of await boxes(page, ".line, .stay b"))
    expect(`${what}: width`, Math.round((right - left) * 10) / 10, 1);
  await page.close();
});
const seam = await begin("remove");
const top = await edge(seam, ROW, "top", -1);
const list = await edge(seam, ".runs", "left");
const end_ = await edge(seam, ".runs", "right");
await at(seam, 0);
const level = await boxes(seam, ".line");
expect("remove: three lines", level.length, 3);
for (const { left, right } of level)
  expect(
    "remove: as wide as the list",
    [
      left,
      right,
    ],
    [
      list,
      end_,
    ],
  );
expect(
  "remove: every line under the seam, nearest first",
  level.every(({ top: at_ }, i) => at_ > (i ? level[i - 1].top : top)),
  true,
);
await at(seam, 159.999);
for (const line of await boxes(seam, ".line"))
  expect("remove: ends on the seam", Math.round(line.top), Math.round(top));
tell("every distance, from the edge to the far side of the line");
await end();
