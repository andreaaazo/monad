// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync } from "node:fs";
import { APCAcontrast, sRGBtoY } from "../kit/apca/package/src/apca-w3.js";
import { hexOf, inGamut, neutral } from "../src/rule.mjs";

const views = JSON.parse(
  readFileSync(new URL("../out/views.json", import.meta.url), "utf8"),
);
const rows = JSON.parse(
  readFileSync(new URL("engine-trials.json", import.meta.url), "utf8"),
);
const prim = JSON.parse(
  readFileSync(
    new URL("../tokens/primitive.tokens.json", import.meta.url),
    "utf8",
  ),
).primitive;
const rgb = (h) =>
  [
    1,
    3,
    5,
  ].map((i) => parseInt(h.slice(i, i + 2), 16));
const lc = (f, b) => Number(APCAcontrast(sRGBtoY(rgb(f)), sRGBtoY(rgb(b))));
const grid = [
  ...Array(89).keys(),
].map((i) => (i + 11) / 100);
for (const mode of [
  "floor",
  "exact",
]) {
  let same = 0;
  const diff = [];
  for (const r of rows) {
    const v = views[r.view][r.role],
      { rules } = JSON.parse(
        readFileSync(
          new URL("../tokens/contrast.json", import.meta.url),
          "utf8",
        ),
      );
    const g = views[r.view][rules.find((x) => x.fg === r.role).on[0]];
    const cand =
      r.family === "neutral"
        ? (L) => neutral(L)
        : (L) => {
            const [, c] = r.family.match(/C ([\d.]+)/),
              [, h] = r.family.match(/H ([\d.]+)/);
            return [
              L,
              Number(c),
              Number(h),
            ];
          };
    const signedLc = Math.abs(lc(v.hex, g.hex)),
      target = mode === "floor" ? Math.floor(signedLc) : signedLc;
    const side = Math.sign(v.oklch[0] - g.oklch[0]);
    const ok = grid.filter(
      (L) =>
        Math.sign(L - g.oklch[0]) === side &&
        inGamut(...cand(L)) &&
        Math.abs(lc(hexOf(...cand(L)), g.hex)) >= target - 1e-9,
    );
    const pick = side > 0 ? Math.min(...ok) : Math.max(...ok);
    if (Math.abs(pick - v.oklch[0]) < 1e-9) same++;
    else diff.push(`${r.view} ${r.role}: ${v.oklch[0]} -> ${pick}`);
  }
  console.log(
    `per-role targets ${mode === "floor" ? "at the signed Lc rounded down to a whole number" : "at the exact signed Lc"}: ${same} of ${rows.length} reproduced`,
  );
  for (const d of diff.slice(0, 12)) console.log("  ", d);
}
