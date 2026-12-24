// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import {
  arch,
  bang,
  box,
  check,
  cross,
  diamond,
  info,
  leaning,
  shape,
  skewed,
} from "./draw.mjs";
export const TOP = 1.75;
export const BASE = 13.75;
export const FOOT = 10.5;
export const LEAN = 4.5;
const MIDDLE = 7.5;
const AIR = 1.25;
const GROUND = 0;
export const STANDS = [
  AIR,
  AIR,
  GROUND,
  GROUND,
];
const left = 8 - (FOOT + LEAN) / 2;
export const signs = {
  error:
    shape(diamond(8, MIDDLE, FOOT / Math.SQRT2), [
      AIR,
      AIR,
      GROUND,
      AIR,
    ]) + cross(8, MIDDLE, 1.7),
  information:
    shape(box(8 - FOOT / 2, TOP, 8 + FOOT / 2, BASE), STANDS) +
    info(8, 4.25, 4),
  success: arch(1.75, TOP, 14.25, BASE, 6.25) + check(8, 8.3),
  warning:
    shape(leaning(left, TOP, left + FOOT, BASE, LEAN), STANDS) +
    skewed(bang(8, 4.25, 4), 8, (TOP + BASE) / 2, LEAN, BASE - TOP),
};
