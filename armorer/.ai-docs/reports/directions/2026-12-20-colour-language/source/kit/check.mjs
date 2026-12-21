// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { readFileSync } from "node:fs";
import {
  APCAcontrast,
  fontLookupAPCA,
  sRGBtoY,
} from "./apca/package/src/apca-w3.js";

const hex = (h) => {
  h = h.replace("#", "");
  return [
    0,
    2,
    4,
  ].map((i) => parseInt(h.slice(i, i + 2), 16));
};
const lc = (fg, bg) => Number(APCAcontrast(sRGBtoY(hex(fg)), sRGBtoY(hex(bg))));
const pairs = JSON.parse(readFileSync(process.argv[2], "utf8"));
let fail = 0;
for (const p of pairs) {
  const v = lc(p.fg, p.bg),
    a = Math.abs(v);
  let ok, need;
  if (p.use === "body") {
    need = "Lc >= 90 for 16 px at 400, Gold body floor 75";
    ok = a >= 90;
  } else if (p.use === "text") {
    const row = fontLookupAPCA(a);
    const px = Number(row[p.weight / 100]);
    need = `lookup: min ${px} px at ${p.weight}, given ${p.size} px`;
    ok = px < 400 && p.size >= px && a >= 45;
  } else if (p.use === "large") {
    need = "text above 36 px: Lc <= 90 and >= lookup";
    const row = fontLookupAPCA(a);
    const px = Number(row[p.weight / 100]);
    ok = a <= 90 && px < 400 && p.size >= px;
  } else if (p.use === "spot") {
    const row = fontLookupAPCA(a + 20);
    const px = Number(row[p.weight / 100]);
    need = `disabled, placeholder or incidental text: lookup with Lc 20 off, never under 30; min ${px} px at ${p.weight}, given ${p.size} px`;
    ok = a >= 30 && px < 400 && p.size >= px;
  } else if (p.use === "nontext") {
    need =
      "focus, mark, graphical object: Lc >= 45 against each adjacent colour";
    ok = a >= 45;
  } else {
    need = "unknown use";
    ok = false;
  }
  if (!ok) fail++;
  console.log(
    `${ok ? "PASS" : "FAIL"}  ${p.name}: ${p.fg} on ${p.bg}  Lc ${v.toFixed(1)}  (${need})`,
  );
}
console.log(`${pairs.length} pairs, ${fail} failing`);
process.exit(fail ? 1 : 0);
