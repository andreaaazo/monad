// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync } from "node:fs";
import { APCAcontrast, sRGBtoY } from "../kit/apca/package/src/apca-w3.js";

const rgb = (hex) =>
  [
    1,
    3,
    5,
  ].map((i) => parseInt(hex.slice(i, i + 2), 16));
const oklch = (hex) => {
  const [r, g, b] = rgb(hex).map((v) =>
    v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4,
  );
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  const a = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s;
  const c = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s;
  const L = 0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s;
  return `${L.toFixed(3)} ${Math.hypot(a, c).toFixed(3)} ${((Math.atan2(c, a) * 180) / Math.PI + 360).toFixed(1) % 360}`;
};
const seen = {};
for (const line of readFileSync(new URL("pairs.txt", import.meta.url), "utf8")
  .trim()
  .split("\n")) {
  const [route, page] = line.split(" ");
  for (const [pair, uses] of Object.entries(
    JSON.parse(line.slice(line.indexOf("{"))),
  )) {
    const [text, ground] = pair.split(" ");
    const entry = (seen[pair] ??= {
      ground,
      lc: APCAcontrast(sRGBtoY(rgb(text)), sRGBtoY(rgb(ground))),
      routes: {},
      text,
    });
    for (const [size, face] of Object.entries(uses))
      (entry.routes[route] ??= new Set()).add(`${size.split("/")[0]} ${face}`);
  }
}
for (const { text, ground, lc, routes } of Object.values(seen).sort(
  (x, y) => Math.abs(x.lc) - Math.abs(y.lc),
)) {
  const uses = Object.entries(routes).map(
    ([route, set]) =>
      `${route}: ${[
        ...set,
      ]
        .sort((x, y) => parseFloat(x) - parseFloat(y))
        .join(", ")}`,
  );
  console.log(
    `${text} (${oklch(text)}) on ${ground} (${oklch(ground)}): Lc ${lc.toFixed(1)}; ${uses.join("; ")}`,
  );
}
