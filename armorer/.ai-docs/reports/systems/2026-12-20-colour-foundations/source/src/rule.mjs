// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { cmax, hexOf, inGamut } from "./oklch.mjs";
export const VOID = [
    0.1015,
    0.0087,
    273.81,
  ],
  PAPER = [
    0.9934,
    0.00448,
    314.81,
  ],
  PEAK = [
    0.4,
    0.019,
  ];
export const hueOf = (L) =>
  VOID[2] + ((PAPER[2] - VOID[2]) * (L - VOID[0])) / (PAPER[0] - VOID[0]);
const lerp = (a, b, t) => a + (b - a) * t;
export const chroma = {
  line: (L) => lerp(VOID[1], PAPER[1], (L - VOID[0]) / (PAPER[0] - VOID[0])),
  tent: (L) =>
    L <= PEAK[0]
      ? lerp(VOID[1], PEAK[1], (L - VOID[0]) / (PEAK[0] - VOID[0]))
      : lerp(PEAK[1], PAPER[1], (L - PEAK[0]) / (PAPER[0] - PEAK[0])),
};
export const r4 = (x) => Math.round(x * 1e4) / 1e4;
export const neutral = (L, rule = "tent") => [
  L,
  r4(chroma[rule](L)),
  Math.round(hueOf(L) * 100) / 100,
];
export { cmax, hexOf, inGamut };
