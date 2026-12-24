// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import * as F from "./k/src/figure.mjs";

const R = (a, b, o = {}) => ({
  better: "less",
  groups: [
    {
      name: "disko default",
      runs: a,
    },
    {
      name: "monados",
      runs: b,
    },
  ],
  measure: "m",
  rule: {
    apart: true,
    percent: 10,
  },
  unit: "ms",
  ...o,
});
const long = R(
  [
    1000000,
    1234567,
    1300000,
  ],
  [
    2000000,
    2100000,
    2200000,
  ],
  {
    better: "more",
    unit: "per second",
  },
);
long.groups[0].name = "disko default with LUKS2 and Btrfs compression";
long.groups[1].name = "monados with the hibernation profile and swap";
const three = {
  ...R(
    [
      10,
      10,
      10,
    ],
    [
      10,
      10,
      11,
    ],
  ),
  groups: [
    {
      name: "NixOS default",
      runs: [
        10,
        10,
        10,
      ],
    },
    {
      name: "saving",
      runs: [
        10,
        10,
        11,
      ],
    },
    {
      name: "fast",
      runs: [
        2,
        2,
        2,
      ],
    },
  ],
};
const five = {
  ...three,
  groups: [
    "one",
    "two",
    "three",
    "four",
    "five",
  ].map((n, i) => ({
    name: "system " + n,
    runs: [
      10 + i * 3,
      11 + i * 3,
      12 + i * 3,
    ],
  })),
};
const near = R(
  [
    100,
    100,
    100,
  ],
  [
    95,
    95,
    95,
  ],
);
const L = [
  [
    "Even: 10 20 30 40 against 60 70 80 90",
    R(
      [
        10,
        20,
        30,
        40,
      ],
      [
        60,
        70,
        80,
        90,
      ],
    ),
  ],
  [
    "Two runs: 100 200, 300 500",
    R(
      [
        100,
        200,
      ],
      [
        300,
        500,
      ],
    ),
  ],
  [
    "Longest names, seven digits",
    long,
  ],
  [
    "One run against five",
    R(
      [
        100,
      ],
      [
        50,
        51,
        52,
        53,
        54,
      ],
    ),
  ],
  [
    "Negative and positive",
    R(
      [
        -5,
        -4,
        -3,
      ],
      [
        4,
        5,
        6,
      ],
    ),
  ],
  [
    "All negative",
    R(
      [
        -5,
        -4,
        -3,
      ],
      [
        -9,
        -8,
        -7,
      ],
    ),
  ],
  [
    "All zero",
    R(
      [
        0,
        0,
        0,
      ],
      [
        0,
        0,
        0,
      ],
    ),
  ],
  [
    "All equal",
    R(
      [
        5,
        5,
        5,
      ],
      [
        5,
        5,
        5,
      ],
    ),
  ],
  [
    "Exactly 10%, 1.00 and 0.90",
    R(
      [
        1,
        1,
        1,
      ],
      [
        0.9,
        0.9,
        0.9,
      ],
    ),
  ],
  [
    "Three things, the third 80% less",
    three,
  ],
  [
    "Five things",
    five,
  ],
  [
    "Five per cent apart",
    near,
  ],
];
const links = [
  "colour",
  "fonts",
  "type",
  "page",
  "measures",
  "data",
]
  .map((f) => `<link rel="stylesheet" href="../src/${f}.css">`)
  .join("");
const pg = (b) =>
  `<!doctype html><html lang="en" data-context="evidence" data-theme="light"><head><meta charset="utf-8">${links}<style>.strong{margin-bottom:.5rem}</style></head><body><div class="frame"><div class="page" style="padding:40px">${b}</div></div></body></html>`;
const li = L.map(
  ([k, r]) => `<div><p class="strong">${k}</p>${F.comparison(r)}</div>`,
).join("");
fs.writeFileSync(
  "k/out/bad-phone.html",
  pg(
    `<div style="display:grid;gap:64px;grid-template-columns:repeat(4,354px)">${li}</div>`,
  ),
);
fs.writeFileSync(
  "k/out/bad-wide.html",
  pg(
    `<div style="display:grid;gap:64px;grid-template-columns:repeat(2,700px)">${li}</div>`,
  ),
);
const rows = [
  long,
  R(
    [
      0,
      0,
      0,
    ],
    [
      5,
      5,
      5,
    ],
    {
      measure: "From zero",
    },
  ),
  R(
    [
      1,
      1,
      1,
    ],
    [
      0.9,
      0.9,
      0.9,
    ],
    {
      measure: "Exactly ten",
    },
  ),
  R(
    [
      1,
      2,
      3,
      4,
      5,
      6,
    ],
    [
      14,
      15,
      16,
    ],
    {
      measure: "Six runs against three",
    },
  ),
  R(
    [
      5,
    ],
    [
      9,
      9,
      9,
    ],
    {
      measure: "One against three",
    },
  ),
  R(
    [
      1,
      1,
      1,
    ],
    [
      2,
      2,
      2,
    ],
    {
      better: undefined,
      measure: "No direction",
    },
  ),
].map((r) => ({
  ...r,
  measure: r.measure === "m" ? "Seven digits" : r.measure,
}));
fs.writeFileSync(
  "k/out/bad-table.html",
  pg(
    F.table(rows, {
      label: "x",
      names: [
        "disko default",
        "monados",
      ],
    }),
  ),
);
fs.writeFileSync(
  "k/jobs/b.json",
  JSON.stringify([
    {
      full: true,
      h: 1500,
      name: "bad-phone",
      page: "out/bad-phone.html",
      w: 1690,
    },
    {
      h: 2400,
      name: "bad-wide",
      page: "out/bad-wide.html",
      w: 1560,
    },
    {
      h: 700,
      name: "bad-table",
      page: "out/bad-table.html",
      w: 1440,
    },
    {
      h: 2600,
      name: "bad-table-390",
      page: "out/bad-table.html",
      w: 390,
    },
  ]),
);
