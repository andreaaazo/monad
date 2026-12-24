// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";

const rows = JSON.parse(fs.readFileSync(process.argv[2]));
const BASE = {
  "Apple HIG": [
    "iOS, default",
    "Body",
  ],
  Atlassian: [
    "web",
    "body",
  ],
  Carbon: [
    "fixed",
    "body02",
  ],
  Cloudscape: [
    "web",
    "body-m",
  ],
  EUI: [
    "web",
    "s",
  ],
  "Fluent 2": [
    "web",
    "body1",
  ],
  Geist: [
    "web",
    "copy-14",
  ],
  "GOV.UK": [
    "desktop",
    "19",
  ],
  "Guardian Source": [
    "web",
    "article17",
  ],
  "Material 3": [
    "web",
    "body-large",
  ],
  Polaris: [
    "desktop",
    "body-md",
  ],
  Primer: [
    "web",
    "body-medium",
  ],
  "Radix Themes": [
    "text",
    "text-3",
  ],
  "Spectrum 2": [
    "desktop",
    "body-m",
  ],
  Tailwind: [
    "web",
    "base",
  ],
  USWDS: [
    "theme default",
    "sm",
  ],
};
const out = [];
for (const [s, [set, st]] of Object.entries(BASE)) {
  const all = rows.filter(
    (r) => r.system === s && !/mobile|small|print|AX5/.test(r.set),
  );
  const b = all.find((r) => r.set === set && r.style === st);
  const u = [
    ...new Set(all.map((r) => r.size)),
  ].sort((a, c) => a - c);
  const big = all.filter((r) => r.size === u.at(-1))[0];
  const w = [
    ...new Set(all.map((r) => r.weight).filter((x) => x != null)),
  ].sort((a, c) => a - c);
  const t = all.map((r) => r.tracking).filter((x) => x != null);
  const st2 = u.slice(1).map((x, i) => x / u[i]);
  out.push({
    above: u.filter((x) => x > b.size).length,
    base: b.size,
    baseLine: b.ratio,
    below: u.filter((x) => x < b.size).length,
    jump: +(u.at(-1) / b.size).toFixed(2),
    max: u.at(-1),
    maxLine: big.ratio,
    min: u[0],
    sizes: u.length,
    steps: `${Math.min(...st2).toFixed(2)}–${Math.max(...st2).toFixed(2)}`,
    styles: all.length,
    system: s,
    track: t.length ? `${Math.min(...t)}…${Math.max(...t)}` : "-",
    weights: w.join("/") || "-",
  });
}
console.table(out);
fs.writeFileSync(process.argv[3], JSON.stringify(out, null, 1));
const lh = rows.filter((r) => r.ratio && !/mobile|small|print|AX5/.test(r.set));
for (const [a, b] of [
  [
    0,
    13,
  ],
  [
    13,
    17,
  ],
  [
    17,
    21,
  ],
  [
    21,
    30,
  ],
  [
    30,
    41,
  ],
  [
    41,
    61,
  ],
  [
    61,
    200,
  ],
]) {
  const v = lh.filter((r) => r.size >= a && r.size < b);
  const per = {};
  for (const r of v) (per[r.system] ??= []).push(r.ratio);
  const med = Object.values(per)
    .map((x) => x.sort((p, q) => p - q)[x.length >> 1])
    .sort((p, q) => p - q);
  console.log(
    `${a}–${b}px: systems ${med.length}, median of the systems' medians ${med[med.length >> 1]}, range ${Math.min(...v.map((r) => r.ratio)).toFixed(2)}–${Math.max(...v.map((r) => r.ratio)).toFixed(2)}`,
  );
}
