// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFile } from "node:fs/promises";
import { launch } from "./browser.mjs";

const [program, base, width = "1440", height = "900"] = process.argv.slice(2);
const CASES = {
  article: "view=full",
  benchmark: "view=full",
  dashboard: "view=full",
  desktop: "view=full",
  form: "view=errors",
  landing: "view=full",
  settings: "view=full",
};
const LAYERS = [
  "grid",
  "space",
  "corners",
  "edges",
  "elevation",
  "roles",
];
const MIXES = {
  c: "all=c",
  ...Object.fromEntries(
    LAYERS.flatMap((layer) =>
      [
        "a",
        "b",
      ].map((letter) => [
        `c, ${layer} of ${letter}`,
        `all=c&${layer}=${letter}`,
      ]),
    ),
  ),
  a: "all=a",
  b: "all=b",
  "b, with corners, edges, elevation and roles of a":
    "all=b&corners=a&edges=a&elevation=a&roles=a",
};
const probe = await readFile(new URL("probe.js", import.meta.url), "utf8");
const browser = await launch(program);
const page = await browser.open();
await page.size(Number(width), Number(height));
const sums = {};
for (const [mix, query] of Object.entries(MIXES)) {
  const sum = {
    boxes: 0,
    cutWords: 0,
    overflow: 0,
    seen: 0,
    sides: 0,
    tall: 0,
  };
  for (const [name, view] of Object.entries(CASES)) {
    await page.go(
      new URL(`${name}.html?${view}&motion=reduced&${query}`, base).href,
    );
    await page.evaluate(probe);
    const taken = await page.evaluate("ARMORER_PROBE()");
    for (const key of Object.keys(sum)) sum[key] += taken[key];
  }
  sums[mix] = sum;
}
await browser.close();
console.log(
  `| Mix, ${width} x ${height}, sums of the seven cases | Words in the first window | Length, px | Sides drawn | Closed boxes | Words cut |`,
);
console.log("| --- | --- | --- | --- | --- | --- |");
for (const [mix, { boxes, cutWords, seen, sides, tall }] of Object.entries(
  sums,
)) {
  const against = (value, key) => {
    const change = Math.round((value / sums.c[key] - 1) * 100);
    return `${value} (${change > 0 ? "+" : ""}${change}%)`;
  };
  console.log(
    `| ${mix} | ${against(seen, "seen")} | ${against(tall, "tall")} | ${against(sides, "sides")} | ${boxes} | ${cutWords} |`,
  );
}
