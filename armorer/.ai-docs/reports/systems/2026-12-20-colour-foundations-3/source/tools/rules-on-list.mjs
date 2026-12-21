// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync } from "node:fs";
import {
  APCAcontrast,
  fontLookupAPCA,
  sRGBtoY,
} from "../kit/apca/package/src/apca-w3.js";
import { chroma, hexOf, hueOf } from "../src/rule.mjs";

const root = new URL("..", import.meta.url).pathname;
const views = JSON.parse(readFileSync(root + "out/views.json", "utf8")),
  { rules } = JSON.parse(readFileSync(root + "tokens/contrast.json", "utf8"));
const lc = (f, b) =>
  Number(
    APCAcontrast(
      sRGBtoY(
        [
          1,
          3,
          5,
        ].map((i) => parseInt(f.slice(i, i + 2), 16)),
      ),
      sRGBtoY(
        [
          1,
          3,
          5,
        ].map((i) => parseInt(b.slice(i, i + 2), 16)),
      ),
    ),
  );
const px = (a, w) => Number(fontLookupAPCA(a)[w / 100]);
for (const [name, C] of Object.entries({
  grey: () => 0,
  line: chroma.line,
  tent: chroma.tent,
})) {
  const hex = (e) => {
    const m = e.ref.match(/^primitive\.neutral\.(\d+)$/);
    if (!m) return e.hex;
    const L = Number(m[1]) / 100;
    return hexOf(L, C(L), hueOf(L));
  };
  let n = 0,
    fail = 0;
  for (const r of rules)
    for (const v of r.views ?? [
      "light",
      "dark",
      "brand",
    ])
      for (const g of r.on) {
        const a = Math.abs(lc(hex(views[v][r.fg]), hex(views[v][g])));
        n++;
        const ok =
          r.use === "body"
            ? a >= 90
            : r.use === "text"
              ? a >= 45 && px(a, r.weight) <= r.size
              : r.use === "large"
                ? a <= 90 && px(a, r.weight) <= r.size
                : r.use === "spot"
                  ? a >= 30 && px(a + 20, r.weight) <= r.size
                  : a >= 45;
        if (!ok) fail++;
      }
  console.log(name, n, "pairs,", fail, "failing");
}
