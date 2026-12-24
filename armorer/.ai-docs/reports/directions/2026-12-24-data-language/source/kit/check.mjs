// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { APCAcontrast, sRGBtoY } from "./apca/package/src/apca-w3.js";

const here = dirname(fileURLToPath(import.meta.url));
const [page, ...args] = process.argv.slice(2);
const data = JSON.parse(readFileSync(join(here, "data.json"), "utf8"));
const expected = {};
for (const [id, c] of Object.entries(data.cases))
  expected[id] = Object.fromEntries(
    c.groups.map((g) => [
      g.name,
      g.runs,
    ]),
  );
data.table.forEach((r, i) => {
  expected["row" + (i + 1)] = Object.fromEntries(
    r.groups.map((g) => [
      g.name,
      g.runs,
    ]),
  );
});
for (const s of data.trend.series)
  expected["trend-" + s] = {
    [s]: data.trend.results.map((t) => t[s]),
  };
const inPage = () => {
  const at = (e, axis) => {
    const r = e.getBoundingClientRect(),
      a = e.dataset.anchor ?? "center";
    if (axis === "y")
      return a === "top"
        ? r.top
        : a === "bottom"
          ? r.bottom
          : (r.top + r.bottom) / 2;
    return a === "left"
      ? r.left
      : a === "right"
        ? r.right
        : (r.left + r.right) / 2;
  };
  const ground = (e) => {
    for (let n = e; n; n = n.parentElement) {
      const c = getComputedStyle(n)
        .backgroundColor.match(/[\d.]+/g)
        .map(Number);
      if (c.length < 4 || c[3] === 1) return c.slice(0, 3);
    }
    return [
      255,
      255,
      255,
    ];
  };
  const paint = (e) => {
    const c = getComputedStyle(e);
    if (e.classList.contains("node"))
      return e.closest("svg") ? c.fill : c.backgroundColor;
    if (e.dataset.ink) return getComputedStyle(e).color;
    if (e.closest("svg"))
      return c.fill !== "none" && e.tagName !== "line" ? c.fill : c.stroke;
    return parseFloat(c.borderTopWidth) > 0
      ? c.borderTopColor
      : c.backgroundColor;
  };
  return {
    charts: [
      ...document.querySelectorAll("[data-chart]"),
    ].map((c) => {
      const axis = c.dataset.axis ?? "x",
        z = c.querySelector("[data-zero]");
      return {
        axis,
        grid: c.querySelectorAll("[data-grid]").length,
        id: c.dataset.case,
        kind: c.dataset.chart,
        nodes: c.querySelectorAll(".node").length,
        runs: [
          ...c.querySelectorAll("[data-run]"),
        ].map((e) => {
          const r = e.getBoundingClientRect();
          return {
            bg: ground(e.parentElement),
            fg: paint(e),
            group: e.dataset.group,
            n: Number(e.dataset.standsFor ?? 1),
            p: at(e, axis),
            r: [
              r.left,
              r.top,
              r.right,
              r.bottom,
            ],
            v: Number(e.dataset.run),
          };
        }),
        says: c.dataset.scaleFrom ?? null,
        width: c.getBoundingClientRect().width,
        written: [
          ...c.querySelectorAll("[data-written]"),
        ].map((e) => ({
          group: e.dataset.group,
          runs: e.dataset.written.split(" ").map(Number),
        })),
        zero: z ? at(z, axis) : null,
      };
    }),
    nodes: [
      ...document.querySelectorAll(".node"),
    ].map((n) => n.getBoundingClientRect().top + scrollY),
  };
};
const raw = execFileSync(
  "node",
  [
    join(here, "tool.mjs"),
    "eval",
    page,
    `JSON.stringify((${inPage})())`,
    ...args,
  ],
  {
    encoding: "utf8",
    maxBuffer: 1 << 28,
  },
);
const out = JSON.parse(raw.slice(raw.indexOf("{")));
const h = Number(args[args.indexOf("--h") + 1] || 900);
let bad = 0;
const fail = (id, x) => {
  bad++;
  console.log(`  FAIL ${id}: ${x}`);
};
const rgb = (c) =>
  c
    .match(/[\d.]+/g)
    .slice(0, 3)
    .map(Number);
for (const c of out.charts) {
  const want = expected[c.id];
  if (!want) {
    fail(c.id, "no such case in data.json");
    continue;
  }
  for (const [g, runs] of Object.entries(want)) {
    const mine = c.runs.filter((r) => r.group === g),
      text = c.written.filter((w) => w.group === g).flatMap((w) => w.runs),
      n = mine.reduce((s, r) => s + r.n, 0) + text.length;
    if (n !== runs.length)
      fail(c.id, `${g}: ${n} runs shown, ${runs.length} kept`);
    const left = [
      ...runs,
    ];
    for (const m of [
      ...mine,
      ...text.map((v) => ({
        v,
      })),
    ]) {
      const i = left.indexOf(m.v);
      if (i < 0) fail(c.id, `${g}: ${m.v} is not a run`);
      else left.splice(i, 1);
    }
  }
  const v = c.runs.map((r) => r.v),
    p = c.runs.map((r) => r.p),
    mv = v.reduce((a, b) => a + b, 0) / v.length,
    mp = p.reduce((a, b) => a + b, 0) / p.length,
    sxx = v.reduce((s, x) => s + (x - mv) ** 2, 0),
    slope =
      c.zero === null
        ? v.reduce((s, x, i) => s + (x - mv) * (p[i] - mp), 0) / sxx
        : v.reduce((s, x, i) => s + x * (p[i] - c.zero), 0) /
          v.reduce((s, x) => s + x * x, 0),
    zero = c.zero ?? mp - slope * mv,
    off = Math.max(...v.map((x, i) => Math.abs(zero + slope * x - p[i])));
  if (off > 1)
    fail(
      c.id,
      `a mark is ${off.toFixed(1)} px from its value${c.zero === null ? "" : ", measured from the zero that is drawn"}`,
    );
  if (c.zero === null && !c.says)
    fail(c.id, "no zero, and no words that say so");
  let hid = 0;
  for (let i = 0; i < c.runs.length; i++)
    for (let j = i + 1; j < c.runs.length; j++) {
      const a = c.runs[i].r,
        b = c.runs[j].r;
      if (
        Math.min(a[2], b[2]) - Math.max(a[0], b[0]) > 0.5 &&
        Math.min(a[3], b[3]) - Math.max(a[1], b[1]) > 0.5
      )
        hid++;
    }
  if (hid) fail(c.id, `${hid} pairs of marks cover each other`);
  const lc = Math.min(
    ...c.runs.map((r) =>
      Math.abs(Number(APCAcontrast(sRGBtoY(rgb(r.fg)), sRGBtoY(r.bg)))),
    ),
  );
  if (lc < 45) fail(c.id, `a mark has Lc ${lc.toFixed(1)}`);
  if (c.grid > 5) fail(c.id, `${c.grid} grid lines`);
  if (c.nodes > 1) fail(c.id, `${c.nodes} nodes`);
  console.log(
    `${c.kind} ${c.id}: ${c.runs.length} marks${c.written.length ? ` and ${c.written.flatMap((w) => w.runs).length} runs written, not placed` : ""}, off ${off.toFixed(2)} px, ${Math.abs(slope).toFixed(4)} px per unit, lowest Lc ${lc.toFixed(1)}, grid ${c.grid}, nodes ${c.nodes}, ${Math.round(c.width)} px wide`,
  );
}
const n = out.nodes.sort((a, b) => a - b);
for (let i = 1; i < n.length; i++)
  if (n[i] - n[i - 1] < h)
    fail(
      "page",
      `two nodes ${Math.round(n[i] - n[i - 1])} px apart, in one view of ${h}`,
    );
console.log(`${out.charts.length} charts, ${bad} problems`);
