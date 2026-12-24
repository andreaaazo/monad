// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import * as F from "./figure.mjs";

const D = JSON.parse(fs.readFileSync(new URL("cases.json", import.meta.url)));
const LINKS = [
  "colour",
  "fonts",
  "type",
  "page",
  "measures",
  "data",
]
  .map((f) => `<link rel="stylesheet" href="../src/${f}.css">`)
  .join("");
const NAMES = [
  "disko default",
  "monados",
];
const save = (name, columns, cells, css = "") =>
  fs.writeFileSync(
    new URL(`../out/${name}.html`, import.meta.url),
    `<!doctype html>
<html lang="en" data-context="evidence" data-theme="light"><head><meta charset="utf-8"><title>${name}</title>${LINKS}<style>.x{display:grid;gap:56px 64px;grid-template-columns:${columns};padding:40px}.x .strong{margin:0 0 1rem}${css}</style></head><body><div class="frame"><div class="page" style="padding:0"><div class="x">${cells.join("")}</div></div></div></body></html>\n`,
  );
const cell = (name, body, kind = "") =>
  `<div class="${kind}"><p class="strong">${name}</p>${body}</div>`;
const WEIGHTS = [
  [
    "Data ink, 6 px (chosen)",
    "",
  ],
  [
    "Text ink, 6 px",
    "ink",
  ],
  [
    "Data ink, 4 px",
    "four",
  ],
  [
    "Data ink, 9 px",
    "nine",
  ],
  [
    "Data ink, 6 px, no cut",
    "whole",
  ],
];
save(
  "x-weight",
  "repeat(5,354px)",
  [
    D.up,
    D.mixed,
  ].flatMap((r) => WEIGHTS.map(([n, k]) => cell(n, F.comparison(r), k))),
  ".ink .plot{--ink:var(--color-text-primary)}.four .plot{--thick:4px}.nine .plot{--thick:9px}.whole .plot{--cut:0px}",
);
const near = D.shorts.at(-1);
const pass = (r) => {
  const d = F.verdict(r),
    top = Math.max(...r.groups.flatMap((g) => g.runs)),
    ask = d.from + Math.sign(d.to - d.from) * d.least;
  return F.comparison(r, {
    need: "",
  }).replace(
    '<i class="d-base"',
    `<i class="pass" style="top:calc(1lh + ${1 - ask / top} * var(--height))"></i><i class="d-base"`,
  );
};
save(
  "x-why-not",
  "repeat(4,354px)",
  [
    D.short,
    near,
  ].flatMap((r) => [
    cell(
      "Words alone, as the route",
      F.comparison(r, {
        need: "",
      }),
    ),
    cell("A short step (chosen)", F.comparison(r)),
    cell("The line to pass", pass(r)),
    cell("A closer look, a second drawing", F.closer(r)),
  ]),
  ".pass{position:absolute;left:56%;right:0;border-top:2px solid var(--color-data-step)}",
);
const five = () =>
  F.table(D.table.slice(0, 5), {
    label: "part",
    names: NAMES,
  });
save(
  "x-row",
  "1312px",
  [
    cell("Run 4 px, cut 1, step 2 (chosen)", five()),
    cell("Run 6 px, cut 2, step 2", five(), "six"),
    cell("Run 4 px, cut 1, step 1", five(), "one"),
  ],
  ".six .row{--thick:var(--data-run-thickness);--cut:var(--data-run-gap)}.one .row{--fine:1px}",
);
const ice = {
  ...D.ice,
  series: D.ice.series.slice(2, 3),
};
save(
  "x-trend",
  "repeat(3,354px)",
  [
    cell("4 px, cut 1 (chosen)", F.trend(ice)),
    cell("6 px, cut 2", F.trend(ice), "six"),
    cell("4 px, no cut", F.trend(ice), "whole"),
  ],
  ".six [class*=small],.six .d-trend{--thick:6px!important;--cut:2px!important}.whole [class*=small],.whole .d-trend{--cut:0px!important}",
);
