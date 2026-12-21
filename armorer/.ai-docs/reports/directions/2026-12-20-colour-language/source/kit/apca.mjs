// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { APCAcontrast, sRGBtoY } from "./apca/package/src/apca-w3.js";

const hex = (h) => {
  h = h.replace("#", "");
  return [
    0,
    2,
    4,
  ].map((i) => parseInt(h.slice(i, i + 2), 16));
};
for (const pair of process.argv.slice(2)) {
  const [fg, bg] = pair.split(":");
  const lc = APCAcontrast(sRGBtoY(hex(fg)), sRGBtoY(hex(bg)));
  console.log(`${fg} on ${bg}: Lc ${Number(lc).toFixed(1)}`);
}
