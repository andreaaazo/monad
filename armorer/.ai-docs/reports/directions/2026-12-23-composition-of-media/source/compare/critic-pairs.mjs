// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import {
  APCAcontrast,
  fontLookupAPCA,
  sRGBtoY,
} from "../kit/apca/package/src/apca-w3.js";

const h = (s) =>
  [
    1,
    3,
    5,
  ].map((i) => parseInt(s.slice(i, i + 2), 16));
const L = (a, b) => APCAcontrast(sRGBtoY(h(a)), sRGBtoY(h(b)));
for (const p of process.argv.slice(2)) {
  const [a, b] = p.split(",");
  console.log(p, L("#" + a, "#" + b));
}
for (const v of [
  60.9,
  72.9,
  77.9,
  85.4,
])
  console.log(v, "needs px at w100..900", fontLookupAPCA(v).join(" "));
