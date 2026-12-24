// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";
import { html, save } from "./build.mjs";
import * as F from "./figure.mjs";
import * as R from "./result.mjs";

const D = JSON.parse(fs.readFileSync(new URL("cases.json", import.meta.url)));
const claims = (r) => {
  const d = R.read(r);
  return R.gate(
    d,
    `${R.esc(d.verdicts[d.lead].claim)} ${R.proof(d, {
      alone: true,
    })}`,
    "page",
  );
};
const swap = (html, ...pairs) =>
  pairs.reduce((text, [from, to]) => {
    if (!text.includes(from)) throw new Error(`not found: ${from}`);
    return text.replace(from, to);
  }, html);
const bars = (r) => {
  const d = R.read(r),
    top = Math.max(...d.levels);
  return `<div class="bars">${d.groups.map((g, k) => `<div><b>${d.level(k)}</b><i style="height:${(d.levels[k] / top) * 10}rem"></i><span>${g.name}</span></div>`).join("")}</div>`;
};
const less = (r, by) => ({
  ...r,
  things: r.things.map((t) => ({
    ...t,
    runs: t.runs.map((x) => Number((x - by).toFixed(1))),
  })),
});
const forced = F.comparison(D.down).match(/<span class="d-step.*?<\/span>/s)[0];
const high = 643.6;
const onTie = swap(F.comparison(D.mixed), [
  '<i class="d-base" aria-hidden="true"></i>',
  `<i class="d-base" aria-hidden="true"></i>${forced
    .replace(/--p:[\d.]+/, `--p:${579.5 / high}`)
    .replace(/--q:[\d.]+/, `--q:${560.2 / high}`)
    .replace(/--out:\d+/, "--out:0")
    .replace(/--into:\d+/, "--into:0")}`,
]);
const lines = [
  0,
  250,
  500,
]
  .map(
    (x) =>
      `<i class="d-line" style="top:calc(1lh + (1 - ${x / 564}) * var(--height));inset-inline:0;position:absolute"></i>`,
  )
  .join("");
const both = swap(F.comparison(D.down), [
  '<i class="d-base" aria-hidden="true"></i>',
  `<i class="d-base" aria-hidden="true"></i>${lines}`,
]);
const legend = `<p class="legend"><i></i> disko default <i class="b"></i> monados</p>${F.comparison(D.down)}`;
const loss = F.comparison(D.down, {
  node: false,
}).replace('class="plot-box"', 'class="plot-box pale"');
const raised = swap(F.comparison(less(D.short, 190)), [
  "0\u00a0µs",
  "190\u00a0µs",
]).replaceAll(
  /(<b>|>)([\d.]+)(?: to ([\d.]+))?</g,
  (_, tag, x, y) =>
    `${tag}${[
      x,
      y,
    ]
      .filter(Boolean)
      .map((v) => Math.round(Number(v) + 190))
      .join(" to ")}<`,
);
const PAIRS = [
  [
    "Draw every run, never its median alone",
    F.comparison(D.mixed),
    "560 against 580, and why it says nothing: one run of 334.",
    bars(D.mixed),
    "Two solid bars: the reader sees a loss that the runs do not hold.",
  ],
  [
    "The step stands only where the rule holds",
    F.comparison(D.mixed),
    "The runs mix: no step, no node, the same weight and place.",
    onTie,
    "A step between medians whose runs mix claims what was not found.",
  ],
  [
    "Every scale starts at zero",
    F.comparison(D.short),
    "7% looks like 7%, and the short step shows the 10% it needed.",
    raised,
    "From 190, 7% looks like half. A trend that must leave zero says so in its title.",
  ],
  [
    "Values or a grid, never both",
    F.comparison(D.down),
    "Up to five runs each: every value is written, so no grid.",
    both,
    "Lines at 250 and 500 beside values that already say it.",
  ],
  [
    "A name stands at its line",
    F.comparison(D.down),
    "The eye never leaves the drawing.",
    legend,
    "A legend sends the eye away and back, for two names that had room.",
  ],
  [
    "A loss is drawn as a win",
    F.comparison(D.down),
    "−34%: the same step, node, weight and place as a gain.",
    loss,
    "Paler, without its node: the page hides what it lost. One exception is written: in one view only the first result has the node.",
  ],
];
const say = [
  [
    "Holds",
    claims(D.up),
    "monados reads the file about 3 times faster.",
  ],
  [
    "Not clear",
    claims(D.mixed),
    "monados writes a large file slightly slower.",
  ],
  [
    "One run",
    claims(D.one),
    "monados cuts the wait by 65%.",
  ],
];
const CSS = `
.pairs{display:grid;grid-template-columns:18rem 354px 354px;gap:4rem 4rem;padding:40px}
.pairs h2{font:var(--heading);margin:0}
.pairs .g-tag{font:var(--data);font-weight:600;margin:0 0 1rem}
.pairs .g-note{font:var(--data);margin:.75rem 0 0}
.bars{display:flex;gap:1rem;height:15.75rem;align-items:flex-end;font:var(--data);border-bottom:1px solid var(--color-border-structure);margin-bottom:2rem}
.bars div{width:8rem;position:relative}.bars i{display:block;background:var(--color-data-series)}.bars span{position:absolute;top:100%;white-space:nowrap}
.legend{font:var(--data);margin:0}.legend i{display:inline-block;width:1rem;height:.375rem;background:var(--color-data-series);vertical-align:middle}.legend .b{margin-left:1rem}
.not .legend + .plot-box .d-name{visibility:hidden}
.pale{opacity:.45}
.says p{font:var(--body);margin:0}`;
save(
  "guides",
  html(
    "Rules, done and not done",
    'data-context="evidence" data-theme="light"',
    `<div class="frame"><div class="page" style="--page-widest:none;padding:0"><div class="pairs">${PAIRS.map(([rule, a, whyA, b, whyB]) => `<h2>${rule}</h2><div><p class="g-tag">Done</p>${a}<p class="g-note">${whyA}</p></div><div class="not"><p class="g-tag">Not done</p>${b}<p class="g-note">${whyB}</p></div>`).join("")}${say.map(([k, a, b]) => `<h2>In a sentence: ${k.toLowerCase()}</h2><div class="says"><p class="g-tag">Done</p><p>${a}</p></div><div class="says not"><p class="g-tag">Not done</p><p>${b}</p></div>`).join("")}</div></div></div>`,
    CSS,
  ),
);
