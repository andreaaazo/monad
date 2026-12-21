// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync } from "node:fs";
import {
  cmax,
  hexOf,
} from "../../../systems/2026-12-21-colour-foundations/source/src/oklch.mjs";

const t = JSON.parse(readFileSync(process.argv[2], "utf8"));
const ch = t.primitive.chromatic;
for (const [h, ls] of Object.entries(ch)) {
  for (const [l, tok] of Object.entries(ls)) {
    if (l.startsWith("$")) {
      continue;
    }
    const [L, C, H] = tok.$value.components;
    const m = cmax(L, H);
    const pct = Math.round((C / m) * 100);
    const C2 = (pct / 100) * m;
    console.log(
      h,
      l,
      "C",
      C,
      "pct",
      pct,
      "C'",
      C2.toFixed(5),
      "dC",
      (C2 - C).toFixed(5),
      hexOf(L, C, H),
      hexOf(L, C2, H),
      hexOf(L, C, H) === hexOf(L, C2, H) ? "same" : "DIFF",
    );
  }
}
