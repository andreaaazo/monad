// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync } from "node:fs";
import {
  APCAcontrast,
  fontLookupAPCA,
  sRGBtoY,
} from "../kit/apca/package/src/apca-w3.js";

const root = new URL("..", import.meta.url).pathname;
const route = JSON.parse(
  readFileSync(root + "../armorer-routes/B/palette.json", "utf8"),
).themes;
const { rules } = JSON.parse(
  readFileSync(root + "tokens/contrast.json", "utf8"),
);
const map = {
  "action.destructive.pressed": "action/destructive",
  "action.primary": "action/primary",
  "action.primary.hover": "action/primary-hover",
  "action.primary.pressed": "action/primary-pressed",
  "border.control": "border/control",
  "border.structure": "border/hairline",
  "data.series": "data/series-1",
  "focus.ring": "focus/ring",
  "mark.node": "mark/node",
  "mark.ring": "mark/ring",
  "state.error": "state/error",
  "state.info": "state/info",
  "state.success": "state/success",
  "state.warning": "state/warning",
  "surface.page": "surface/page",
  "surface.pressed": "surface/pressed",
  "surface.raised": "surface/raised",
  "text.disabled": "text/disabled",
  "text.display": "text/display",
  "text.inverse": "text/inverse",
  "text.primary": "text/primary",
  "text.secondary": "text/secondary",
};
const hex = (t, k) => {
  const m = map[k.replace("color.", "")];
  return m && route[t][m] ? route[t][m].hex : null;
};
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
let n = 0,
  fail = 0,
  skipped = 0;
const fails = [];
for (const r of rules)
  for (const t of (
    r.views ?? [
      "light",
      "dark",
    ]
  ).filter((v) => v !== "brand"))
    for (const g of r.on) {
      const f = hex(t, r.fg),
        b = hex(t, g);
      if (!f || !b) {
        skipped++;
        continue;
      }
      const a = Math.abs(lc(f, b));
      n++;
      const ok =
        r.use === "body"
          ? a >= 75 && px(a, r.weight) <= r.size
          : r.use === "text"
            ? a >= 45 && px(a, r.weight) <= r.size
            : r.use === "large"
              ? a <= 90 && px(a, r.weight) <= r.size
              : r.use === "spot"
                ? a >= 30 && px(a + 20, r.weight) <= r.size
                : a >= 45;
      if (!ok) {
        fail++;
        fails.push(`${t} ${r.fg} on ${g} ${a.toFixed(1)}`);
      }
    }
console.log(
  `route B's own values on the same rules (light and dark, the roles it has): ${n} pairs, ${fail} failing, ${skipped} pairs with a role route B lacks`,
);
fails.forEach((f) => console.log("  " + f));
