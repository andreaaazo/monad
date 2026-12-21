// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync, writeFileSync } from "node:fs";
import { APCAcontrast, sRGBtoY } from "../kit/apca/package/src/apca-w3.js";
import { hexOf, neutral } from "../src/rule.mjs";

const dir = process.argv[2];
const rows = JSON.parse(
  readFileSync(new URL("engine-trials.json", import.meta.url), "utf8"),
);
const read = (p) => JSON.parse(readFileSync(`${dir}/${p}`, "utf8"));
const write = (p, o) =>
  writeFileSync(`${dir}/${p}`, JSON.stringify(o, null, 2) + "\n");
const prim = read("tokens/primitive.tokens.json");
const rgb = (h) =>
  [
    1,
    3,
    5,
  ].map((i) => parseInt(h.slice(i, i + 2), 16));
const lc = (a, b) =>
  Number(APCAcontrast(sRGBtoY(rgb(hexOf(...a))), sRGBtoY(rgb(hexOf(...b)))));
const key = (L) => String(Math.round(L * 100));
const pick = {};
for (const r of rows) pick[`${r.view} ${r.role}`] = r;
for (const view of [
  "light",
  "dark",
]) {
  const page = view === "light" ? neutral(0.96) : neutral(0.19);
  const p = pick[`${view} color.text.primary`],
    s = pick[`${view} color.text.secondary`];
  let L = p.least;
  const dir1 = view === "light" ? -0.01 : 0.01;
  while (
    Math.abs(lc(neutral(L), page)) - Math.abs(lc(neutral(s.least), page)) <
    10
  )
    L = Math.round((L + dir1) * 100) / 100;
  p.least = L;
}
const changes = [];
for (const view of [
  "light",
  "dark",
]) {
  const file = `tokens/theme/${view}.tokens.json`,
    t = read(file);
  for (const r of rows.filter((x) => x.view === view)) {
    let ref;
    if (r.family === "neutral") {
      ref = `primitive.neutral.${key(r.least)}`;
      prim.primitive.neutral[key(r.least)] ??= {
        $description: "Variant step.",
        $value: {
          colorSpace: "oklch",
          components: neutral(r.least),
        },
      };
    } else {
      const [, h] = r.family.match(/H ([\d.]+)/),
        [, c] = r.family.match(/C ([\d.]+)/);
      const hk = String(Math.round(Number(h)));
      prim.primitive.chromatic[hk][key(r.least)] ??= {
        $description: "Variant step.",
        $value: {
          colorSpace: "oklch",
          components: [
            r.least,
            Number(c),
            Number(h),
          ],
        },
      };
      ref = `primitive.chromatic.${hk}.${key(r.least)}`;
    }
    const path = r.role.split(".").slice(1);
    let node = t.color;
    for (const k of path) node = node[k];
    const tok = node.$value !== undefined ? node : node.$root;
    if (tok.$value !== `{${ref}}`)
      changes.push(`${view} ${r.role}: ${tok.$value} -> {${ref}}`);
    tok.$value = `{${ref}}`;
  }
  write(file, t);
}
write("tokens/primitive.tokens.json", prim);
console.log(changes.length, "role values change");
for (const c of changes) console.log(c);
