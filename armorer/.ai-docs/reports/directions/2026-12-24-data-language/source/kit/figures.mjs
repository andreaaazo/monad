// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const [page, ...args] = process.argv.slice(2);
const data = JSON.parse(readFileSync(join(here, "data.json"), "utf8"));
const known = new Set([
  "0",
  "100",
  "200",
  "300",
  "10",
  "26",
  "13",
  "7",
  "15",
  "5",
  "2",
  "3",
  "1",
  "99",
]);
const add = (text) => {
  for (const n of String(text).match(/\d+(?:\.\d+)?/g) ?? []) known.add(n);
};
const even = (v, d) => {
  const w = v * 10 ** d;
  const f = Math.floor(w);
  return (
    (Math.abs(w - f - 0.5) < 1e-6 ? f + (f % 2) : Math.round(w)) /
    10 ** d
  ).toFixed(d);
};
for (const c of [
  ...Object.values(data.cases),
  ...data.table,
])
  for (const g of c.groups) {
    const d = String(g.median ?? "0").split(".")[1]?.length ?? 0;
    for (const v of [
      g.median,
      g.low,
      g.high,
      ...g.runs.map((r) => even(r, d)),
    ])
      if (v !== undefined && v !== null) add(v);
    if (g.runs.every(Number.isInteger)) for (const v of g.runs) add(v);
  }
for (const c of [
  ...Object.values(data.cases),
  ...data.table,
])
  add(c.change ?? "");
for (const t of data.trend.results) {
  for (const s of data.trend.series) add(even(t[s], 0));
  add(Number(t.date.slice(8)));
}
for (const w of readFileSync(join(here, "KIT.md"), "utf8").match(
  /"[^"]*\d[^"]*"|`[^`]*\d[^`]*`/g,
) ?? [])
  add(w);
const raw = execFileSync(
  "node",
  [
    join(here, "tool.mjs"),
    "eval",
    page,
    "JSON.stringify(document.body.innerText)",
    ...args,
  ],
  {
    encoding: "utf8",
  },
);
const text = JSON.parse(raw.slice(raw.indexOf('"')));
const lost = [
  ...new Set((text.match(/\d+(?:\.\d+)?/g) ?? []).filter((n) => !known.has(n))),
];
console.log(
  `${page}: ${lost.length ? `FAIL not in the content: ${lost.join(", ")}` : "every figure is in the content"}`,
);
process.exitCode = lost.length ? 1 : 0;
