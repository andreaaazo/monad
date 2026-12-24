// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";

const here = (p) => new URL(p, import.meta.url);
const read = (p) => fs.readFileSync(here(`../out/${p}.html`), "utf8");
const seeds = [
  [
    "run-lost",
    "cases",
    (h) => h.replace(/<td role="cell" class="d-run last".*?<\/td>/, ""),
    "known",
  ],
  [
    "run-moved",
    "cases",
    (h) => h.replace("--v:0.9", "--v:0.93"),
    "true distance",
  ],
  [
    "node-moved",
    "cases",
    (h) => h.replace(/--q:0\.946\d*/, "--q:0.9"),
    "the node on the median",
  ],
  [
    "node-on-tie",
    "cases",
    (h) => h.replace('<i class="cap"></i>', '<i class="node"></i>'),
    "the mark follows the rule",
  ],
  [
    "step-gone",
    "cases",
    (h) => h.replace(/<span class="d-step need.*?10%<\/span><\/span>/, ""),
    "why not is drawn",
  ],
  [
    "short-step-long",
    "cases",
    (h) => h.replace(/(d-step need.*?--q:)0\.\d+/, "$10.8"),
    "the short step is the rule",
  ],
  [
    "small-text",
    "cases",
    (h) =>
      h.replace(
        "</head>",
        "<style>.d-scale{font-size:14px!important}</style></head>",
      ),
    "text size",
  ],
  [
    "label-on-run",
    "cases",
    (h) =>
      h.replace(
        "</head>",
        "<style>.d-name{margin-top:-1rem!important}</style></head>",
      ),
    "words off the runs",
  ],
  [
    "too-wide",
    "table",
    (h) =>
      h.replace(
        "</head>",
        "<style>.d-table{width:1700px!important}</style></head>",
      ),
    "inside the page",
  ],
  [
    "grid-dense",
    "trend",
    (h) => h.replace(/(<i class="d-line".*?<\/i>)/, "$1$1$1"),
    "grid",
  ],
  [
    "row-word",
    "table",
    (h) => h.replace("−34%, worse", "−34%, better"),
    "the words of a row",
  ],
  [
    "row-step",
    "table",
    (h) => h.replace(/<span class="d-step.*?<\/span>/, ""),
    "the mark follows the rule",
  ],
  [
    "trend-lost",
    "trend",
    (h) => h.replace(/ class="d-run" style="--v:0\.\d+"/, ""),
    "every run",
  ],
  [
    "claim-small",
    "cases",
    (h) => h.replace("claim claim-3", "claim claim-2"),
    "the claim is its lines",
  ],
  [
    "two-nodes",
    "cases",
    (h) => h.replace(/<section class="case" id="mixed">.*?<\/section>/s, ""),
    "one node in a view",
  ],
];
const canvas = [
  [
    "c-run-moved",
    "c-slide",
    (h) =>
      h.replace(
        /(class="s-run" style="left:0\.00px;width:[\d.]+px;top:)(\d+)/,
        (_, a, y) => a + (Number(y) - 9),
      ),
    "true distance",
  ],
  [
    "c-value-moved",
    "c-slide",
    (h) =>
      h.replace(
        /(s-value" style="left:[\d.]+px;top:)([\d.]+)/,
        (_, a, y) => a + (Number(y) - 90),
      ),
    "the value on its line",
  ],
  [
    "c-run-lost",
    "c-slide",
    (h) => h.replace(/<i class="s-run".*?<\/i>/, ""),
    "every run",
  ],
  [
    "c-node-on-tie",
    "c-slide-mixed",
    (h) =>
      h.replace(
        "</main>",
        '<i class="c-node" style="left:9px;top:9px;width:9px;height:9px"></i></main>',
      ),
    "the mark follows the rule",
  ],
  [
    "c-two-nodes",
    "c-sheet",
    (h) =>
      h.replace(
        "</main>",
        '<i class="c-node" style="left:9px;top:900px;width:9px;height:9px"></i></main>',
      ),
    "the mark follows the rule",
  ],
  [
    "c-dots",
    "c-cover-ten",
    (h) => h.replace(/height:8px/g, "height:16px"),
    "a run is a line",
  ],
];
const jobs = [
  ...seeds,
  ...canvas,
].map(([name, page, change]) => {
  const before = read(page),
    after = change(before);
  if (before === after) throw new Error(`${name} changes nothing`);
  fs.writeFileSync(here(`../out/seed-${name}.html`), after);
  return name.startsWith("c-")
    ? {
        eval: `out/check-${page}.js`,
        h: 1080,
        name,
        page: `out/seed-${name}.html`,
        w: 1920,
      }
    : {
        eval: "out/check-page.js",
        h: 900,
        name,
        page: `out/seed-${name}.html`,
        theme: "light",
        w: 1440,
      };
});
fs.writeFileSync(here("../jobs/s0.json"), JSON.stringify(jobs));
fs.writeFileSync(
  here("../jobs/seeds.txt"),
  [
    ...seeds,
    ...canvas,
  ]
    .map(([n, , , r]) => `${n}\t${r}`)
    .join("\n"),
);
