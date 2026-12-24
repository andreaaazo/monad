// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import * as F from "./src/figure.mjs";

const D = JSON.parse(fs.readFileSync("./src/cases.json")),
  T = D.ice,
  top = 20;
const pick = (...n) => ({
  ...T,
  series: n.map((k) => T.series.find((s) => s.name === k)),
});
const ov = (s, node) => {
  const v = s.runs.filter((x) => x !== null),
    a = F.median(v.slice(0, 10)) / top,
    b = F.median(v.slice(-10)) / top,
    n = T.lanes.length;
  const L = (l, w, bt, h, c) =>
    `<i style="position:absolute;z-index:2;left:${l};width:${w};bottom:calc(1lh + .25rem + ${bt} * var(--height));${h ? `height:calc(${h} * var(--height));border-left` : "border-top"}:2px solid var(--color-data-step)"></i>`;
  const X = (i) => `calc(var(--gutter) + (100% - var(--gutter)) * ${i / n})`;
  return (
    L(X(10), `calc((100% - var(--gutter)) * ${(n - 20) / n})`, a) +
    L(X(n - 10), "0", b, a - b) +
    (node
      ? `<i style="position:absolute;z-index:3;width:.875rem;height:.875rem;box-sizing:content-box;border:2px solid var(--color-mark-ring);border-radius:50%;background:var(--color-mark-node);left:calc(${X(n - 10)} - .4375rem - 1px);bottom:calc(1lh + .25rem + ${b} * var(--height) - .4375rem - 2px)"></i>`
      : "")
  );
};
const step = (t) => {
  let h = F.trend(t, {
    note: "Million km², one value a year from 1979 to 2026. The step goes from the median of the first ten years to that of the last ten.",
  });
  let i = 0;
  return h.replace(
    /<div class="d-field">/g,
    (m) => `${m}${ov(t.series[i], i++ === 0)}`,
  );
};
const m = (k, a) =>
  F.median(
    T.series
      .find((s) => s.name === k)
      .runs.filter((x) => x !== null)
      .slice(...a),
  );
const f = (k) =>
  `${m(
    k,
    [
      0,
      10,
    ],
  ).toFixed(2)} to ${m(
    k,
    [
      -10,
    ],
  ).toFixed(2)}`;
let src = fs.readFileSync("out/trend.html", "utf8");
const cut = src.indexOf('<section class="case" id="ice">'),
  end = src.indexOf("</section>", cut) + 10;
const part = (h, c, p, f) =>
  `<section class="case" id="ice"><h2 class="heading">${h}</h2><p class="unit"><span class="lead"><span class="claim claim-3">${c}</span></span> <span class="proof">${p}</span></p><div class="d-figure full">${f}</div></section>`;
fs.writeFileSync(
  "out/tt.html",
  src.slice(0, cut) +
    part(
      "Arctic sea ice shrank most in September",
      "−2.5",
      `million km² in September: ${f("September")}, the medians of the first ten years and of the last ten, from 1979 to 2026. In March −1.4: ${f("March")}.`,
      step(pick("September", "March")),
    ) +
    src.slice(end),
);
for (const k of [
  "September",
  "March",
])
  console.log(
    k,
    m(
      k,
      [
        0,
        10,
      ],
    ),
    m(
      k,
      [
        -10,
      ],
    ),
    (
      m(
        k,
        [
          -10,
        ],
      ) -
      m(
        k,
        [
          0,
          10,
        ],
      )
    ).toFixed(2),
  );
fs.writeFileSync(
  "jobs/tt.json",
  JSON.stringify([
    {
      full: true,
      h: 900,
      name: "tt-1440",
      page: "out/tt.html",
      theme: "light",
      w: 1440,
    },
    {
      full: true,
      h: 844,
      name: "tt-390",
      page: "out/tt.html",
      theme: "light",
      w: 390,
    },
  ]),
);
