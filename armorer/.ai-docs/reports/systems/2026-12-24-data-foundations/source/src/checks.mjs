// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";

const here = (p) => new URL(p, import.meta.url);
const D = JSON.parse(fs.readFileSync(here("cases.json"))),
  S = JSON.parse(fs.readFileSync(here("specimen.json")));
const uneven = {
    ...D.five,
    groups: [
      D.five.groups[0],
      {
        ...D.five.groups[1],
        runs: D.five.groups[1].runs.slice(0, 3),
      },
    ],
  },
  missing = {
    ...D.one,
    groups: [
      {
        ...D.one.groups[0],
        runs: [],
      },
      D.one.groups[1],
    ],
  };
const raw = [
  ...[
    "up",
    "down",
    "mixed",
    "short",
    "less",
    "five",
    "upload",
    "ten",
    "three",
    "one",
    "still",
    "two",
    "many",
  ].map((k) => D[k]),
  ...D.shorts,
  uneven,
  missing,
  S.share,
];
const body = fs.readFileSync(here("check.js"), "utf8");
for (const [name, least, one, wide] of [
  [
    "page",
    18,
    true,
    true,
  ],
  [
    "narrow",
    18,
    true,
    false,
  ],
  [
    "states",
    18,
    false,
    false,
  ],
  [
    "zoom",
    18,
    false,
    false,
  ],
])
  fs.writeFileSync(
    here(`../out/check-${name}.js`),
    `const RAW=${JSON.stringify(raw)},TABLE=${JSON.stringify(D.table)},SERIES=${JSON.stringify(
      [
        ...D.trend.series,
        ...D.ice.series,
        ...S.chroma.series,
      ],
    )},LEAST=${least},ONE=${one},WIDE=${wide};${body}`,
  );
const jobs = [];
for (const p of [
  "cases",
  "trend",
  "table",
  "specimen",
]) {
  for (const [w, h, k] of [
    [
      1440,
      900,
      "page",
    ],
    [
      1920,
      1080,
      "page",
    ],
    [
      1280,
      800,
      "page",
    ],
    [
      1024,
      768,
      "narrow",
    ],
    [
      768,
      1024,
      "narrow",
    ],
    [
      390,
      844,
      "narrow",
    ],
    [
      320,
      640,
      "narrow",
    ],
  ])
    for (const theme of [
      "light",
      "dark",
    ])
      jobs.push({
        eval: `out/check-${k}.js`,
        h,
        name: `${p}-${w}-${theme}`,
        page: `out/${p}.html`,
        theme,
        w,
      });
  jobs.push({
    eval: "out/check-zoom.js",
    h: 900,
    name: `${p}-1440-zoom`,
    page: `out/${p}.html`,
    theme: "light",
    w: 1440,
    zoomtext: 200,
  });
  jobs.push({
    eval: "out/check-zoom.js",
    h: 844,
    name: `${p}-390-zoom`,
    page: `out/${p}.html`,
    theme: "light",
    w: 390,
    zoomtext: 200,
  });
  for (const w of [
    1440,
    390,
  ])
    jobs.push({
      eval: "out/check-zoom.js",
      h: 844,
      name: `${p}-${w}-spacing`,
      page: `out/${p}.html`,
      spacing: true,
      theme: "light",
      w,
    });
}
for (const [n, w] of [
  [
    "states-phone",
    1690,
  ],
  [
    "states-least",
    1760,
  ],
  [
    "states-wide",
    2300,
  ],
])
  jobs.push({
    eval: "out/check-states.js",
    h: 900,
    name: n,
    page: `out/${n}.html`,
    w,
  });
jobs.push({
  eval: "out/check-narrow.js",
  h: 352,
  name: "readme",
  page: "out/readme-light.html",
  w: 288,
});
const n = 6;
for (let i = 0; i < n; i++)
  fs.writeFileSync(
    here(`../jobs/c${i}.json`),
    JSON.stringify(jobs.filter((_, k) => k % n === i)),
  );
console.log(jobs.length);
