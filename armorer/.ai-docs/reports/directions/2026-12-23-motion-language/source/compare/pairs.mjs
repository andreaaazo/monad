// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { APCAcontrast, sRGBtoY } from "../kit/apca/package/src/apca-w3.js";

const part = (h, i) => parseInt(h.slice(i, i + 2), 16);
const y = (h) =>
  sRGBtoY(
    [
      1,
      3,
      5,
    ].map((i) => part(h, i)),
  );
const oklch = (h) => {
  const [r, g, b] = [
    1,
    3,
    5,
  ].map((i) => {
    const v = part(h, i) / 255;
    return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
  });
  const [l, m, s] = [
    [
      0.4122214708,
      0.5363325363,
      0.0514459929,
    ],
    [
      0.2119034982,
      0.6806995451,
      0.1073969566,
    ],
    [
      0.0883024619,
      0.2817188376,
      0.6299787005,
    ],
  ].map(([x, z, w]) => Math.cbrt(x * r + z * g + w * b));
  const L = 0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s;
  const A = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s;
  const B = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s;
  return `${L.toFixed(3)} ${Math.hypot(A, B).toFixed(3)} ${((Math.atan2(B, A) * 180) / Math.PI + 360).toFixed(1) % 360}`;
};
const PAIRS = [
  [
    "A, C",
    "line that marks, light page",
    "#15161C",
    "#F3F1F4",
  ],
  [
    "A, C",
    "line that marks, dark page",
    "#F0EDF1",
    "#121319",
  ],
  [
    "A, C",
    "line that marks, Brand",
    "#F0EDF1",
    "#030306",
  ],
  [
    "A",
    "lines at rest, light page",
    "#7883B2",
    "#F3F1F4",
  ],
  [
    "A",
    "lines at rest, dark page",
    "#9AA3C5",
    "#121319",
  ],
  [
    "A",
    "lines at rest, Brand",
    "#9AA3C5",
    "#030306",
  ],
  [
    "A",
    "edge of the dialog, light",
    "#7883B2",
    "#FDFBFE",
  ],
  [
    "A",
    "edge of the dialog, dark",
    "#9AA3C5",
    "#1E1F26",
  ],
  [
    "A",
    "fold of the slide and A4",
    "#4A4954",
    "#F3F1F4",
  ],
  [
    "A",
    "fold of the cover",
    "#9F9DA5",
    "#030306",
  ],
  [
    "B",
    "text on the dark sheet",
    "#FDFBFE",
    "#15161C",
  ],
  [
    "B",
    "node on the dark sheet",
    "#B184FF",
    "#15161C",
  ],
  [
    "B",
    "rings and edges, light",
    "#15161C",
    "#F3F1F4",
  ],
  [
    "B",
    "edges of the cover",
    "#9AA3C5",
    "#030306",
  ],
  [
    "C",
    "hairlines, light",
    "#7883B2",
    "#F3F1F4",
  ],
  [
    "C",
    "hairlines, cover",
    "#9AA3C5",
    "#030306",
  ],
  [
    "C",
    "name on the ink mass",
    "#FDFBFE",
    "#15161C",
  ],
  [
    "A, B, C",
    "15 s and 7.34 s, light",
    "#41414C",
    "#F3F1F4",
  ],
  [
    "A, B, C",
    "7.34 s, cover",
    "#DFDDE1",
    "#030306",
  ],
  [
    "A, B, C",
    "node, light page",
    "#B184FF",
    "#F3F1F4",
  ],
  [
    "A, B, C",
    "node, dark page",
    "#B184FF",
    "#121319",
  ],
  [
    "A, B, C",
    "node, cover",
    "#B184FF",
    "#030306",
  ],
];
for (const [route, use, front, back] of PAIRS)
  console.log(
    `${route} | ${use} | ${front} ${oklch(front)} | ${back} ${oklch(back)} | ${APCAcontrast(y(front), y(back)).toFixed(1)}`,
  );
