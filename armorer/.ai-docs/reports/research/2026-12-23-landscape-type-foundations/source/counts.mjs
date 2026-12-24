// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";

const rows = JSON.parse(fs.readFileSync(process.argv[2]));
const cmp = JSON.parse(fs.readFileSync(process.argv[3]));
const web = rows.filter((r) => !/mobile|small|print|AX5/.test(r.set));
const S = [
  ...new Set(web.map((r) => r.system)),
];
const med = (a) => {
  a = [
    ...a,
  ].sort((x, y) => x - y);
  return a.length % 2
    ? a[a.length >> 1]
    : (a[a.length / 2 - 1] + a[a.length / 2]) / 2;
};
console.log("systems", S.length, "styles", web.length, "rows", rows.length);
console.log(
  "base median",
  med(cmp.map((c) => c.base)),
  "jump median",
  med(cmp.map((c) => c.jump)).toFixed(2),
  "sizes",
  Math.min(...cmp.map((c) => c.sizes)),
  Math.max(...cmp.map((c) => c.sizes)),
  "below",
  cmp.map((c) => c.system + ":" + c.below).join(" "),
);
console.log(
  "base line >=1.5:",
  cmp
    .filter((c) => c.baseLine >= 1.5)
    .map((c) => c.system)
    .join(", "),
  "| below:",
  cmp
    .filter((c) => c.baseLine < 1.5)
    .map((c) => c.system + " " + c.baseLine.toFixed(2))
    .join(", "),
);
console.log(
  "a size in 31-58:",
  S.filter((s) => web.some((r) => r.system === s && r.size > 30 && r.size < 59))
    .length,
  "without:",
  S.filter(
    (s) => !web.some((r) => r.system === s && r.size > 30 && r.size < 59),
  ).join(),
);
for (const m of [
  4,
  2,
]) {
  console.log(
    "line multiples of",
    m,
    S.map((s) => {
      const v = web.filter((r) => r.system === s && r.line);
      return `${s} ${v.filter((r) => Math.abs(r.line / m - Math.round(r.line / m)) < 0.02).length}/${v.length}`;
    }).join("; "),
  );
}
console.log(
  "at 24px:",
  web
    .filter((r) => r.size === 24 && r.ratio)
    .map((r) => `${r.system} ${r.style} ${r.ratio.toFixed(2)}`)
    .join("; "),
);
console.log(
  "at 18px:",
  web
    .filter((r) => r.size === 18 && r.ratio)
    .map((r) => `${r.system} ${r.style} ${r.line}`)
    .join("; "),
);
console.log(
  "body styles >=18:",
  web
    .filter(
      (r) =>
        r.size >= 18 &&
        /body|copy|text|article|paragraph/i.test(r.style) &&
        r.weight <= 450,
    )
    .map((r) => `${r.system} ${r.style} ${r.size}`)
    .join("; "),
);
for (const s of S) {
  const v = web.filter((r) => r.system === s && r.weight);
  if (!v.length) continue;
  const mx = Math.max(...v.map((r) => r.size));
  const big = [
      ...new Set(v.filter((r) => r.size === mx).map((r) => r.weight)),
    ],
    heavy = Math.max(...v.filter((r) => r.size < mx).map((r) => r.weight));
  console.log(
    "weight",
    s,
    "largest",
    mx,
    big.join("/"),
    "heaviest below",
    heavy,
  );
}
