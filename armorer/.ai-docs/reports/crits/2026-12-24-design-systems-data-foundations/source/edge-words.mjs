// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import * as F from "./src/figure.mjs";

const R = (a, b, o = {}) => ({
  better: "less",
  groups: [
    {
      name: "A",
      runs: a,
    },
    {
      name: "B",
      runs: b,
    },
  ],
  measure: "m",
  rule: {
    percent: 10,
  },
  unit: "ms",
  ...o,
});
console.log(
  "one against three:",
  F.change(
    R(
      [
        5,
      ],
      [
        1,
        2,
        3,
      ],
    ),
  ),
  "| no direction:",
  F.change(
    R(
      [
        10,
        10,
      ],
      [
        20,
        20,
      ],
      {
        better: undefined,
      },
    ),
  ),
);
const t = F.table(
  [
    R(
      [
        1,
        2,
        3,
      ],
      [
        4,
        5,
        6,
      ],
    ),
    R(
      [
        1,
        2,
        3,
        4,
        5,
      ],
      [
        4,
        5,
        6,
        7,
        8,
      ],
    ),
  ],
  {
    label: "x",
    names: [
      "A",
      "B",
    ],
  },
);
console.log("table of 3 and 5 runs:", t.match(/\d runs each/g));
let h = fs.readFileSync("out/c-cover-ten.html", "utf8");
fs.writeFileSync(
  "out/nc.html",
  h
    .replace(
      /font-size:158px;line-height:110.6px/,
      "font-size:112px;line-height:110.6px",
    )
    .replace("NixOS default 22", "NixOS default 22 ms"),
);
fs.writeFileSync(
  "jobs/nc.json",
  JSON.stringify([
    {
      h: 630,
      name: "nc",
      page: "out/nc.html",
      w: 1200,
    },
  ]),
);
