// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync, writeFileSync } from "node:fs";
import {
  APCAcontrast,
  fontLookupAPCA,
  sRGBtoY,
} from "../kit/apca/package/src/apca-w3.js";

const root = new URL("..", import.meta.url).pathname;
const views = JSON.parse(readFileSync(root + "out/views.json", "utf8"));
const { rules } = JSON.parse(
  readFileSync(root + "tokens/contrast.json", "utf8"),
);
const roles = Object.keys(views.light);
const grounds = new Set(rules.flatMap((r) => r.on)),
  fgs = new Set(rules.map((r) => r.fg));
for (const r of rules)
  for (const k of [
    r.fg,
    ...r.on,
  ])
    if (!roles.includes(k))
      throw new Error(`contrast rule names no role: ${k}`);
const unaccounted = roles.filter((k) => !fgs.has(k) && !grounds.has(k));
if (unaccounted.length)
  throw new Error(`roles in no contrast rule: ${unaccounted.join(", ")}`);
const nonSurfaceFree = roles.filter(
  (k) => !k.startsWith("color.surface.") && !fgs.has(k),
);
if (nonSurfaceFree.length)
  throw new Error(
    `roles never measured as a foreground: ${nonSurfaceFree.join(", ")}`,
  );
const rgb = (h) =>
  [
    1,
    3,
    5,
  ].map((i) => parseInt(h.slice(i, i + 2), 16));
const lc = (f, b) => Number(APCAcontrast(sRGBtoY(rgb(f)), sRGBtoY(rgb(b))));
const px = (a, w) => Number(fontLookupAPCA(a)[w / 100]);
const rows = [];
let fail = 0;
for (const r of rules)
  for (const view of r.views ?? [
    "light",
    "dark",
    "brand",
  ])
    for (const g of r.on) {
      const f = views[view][r.fg].hex,
        b = views[view][g].hex,
        v = lc(f, b),
        a = Math.abs(v);
      let ok, need;
      if (r.use === "body") {
        need = `body: Lc >= 75 and lookup ${px(a, r.weight)} px at ${r.weight}`;
        ok = a >= 75 && px(a, r.weight) <= r.size;
      } else if (r.use === "text") {
        need = `lookup ${px(a, r.weight)} px at ${r.weight}`;
        ok = a >= 45 && px(a, r.weight) <= r.size;
      } else if (r.use === "large") {
        need = `Lc <= 90, lookup ${px(a, r.weight)} px at ${r.weight}`;
        ok = a <= 90 && px(a, r.weight) <= r.size;
      } else if (r.use === "spot") {
        const p = px(a + 20, r.weight);
        need = `non-fluent: lookup of Lc + 20 gives ${p} px at ${r.weight}, Lc >= 30`;
        ok = a >= 30 && p <= r.size;
      } else {
        need = "Lc >= 45";
        ok = a >= 45;
      }
      if (!ok) fail++;
      rows.push({
        bg: g,
        bgHex: b,
        fg: r.fg,
        fgHex: f,
        lc: Math.round(v * 10) / 10,
        need,
        ok,
        size: r.size,
        use: r.use,
        view,
        weight: r.weight,
      });
    }
writeFileSync(root + "out/matrix.json", JSON.stringify(rows, null, 1) + "\n");
for (const v of [
  "light",
  "dark",
  "brand",
]) {
  const r = rows.filter((x) => x.view === v);
  console.log(v, r.length, "pairs,", r.filter((x) => !x.ok).length, "failing");
}
for (const r of rows.filter((x) => !x.ok))
  console.log("FAIL", r.view, r.fg, "on", r.bg, r.fgHex, r.bgHex, r.lc, r.need);
process.exit(fail ? 1 : 0);
