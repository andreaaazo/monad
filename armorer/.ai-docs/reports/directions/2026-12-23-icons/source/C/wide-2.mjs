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

const B = 13.75;
const AIR = [
  1.25,
  1.25,
  0,
  0,
];
const set = ({
  top,
  half,
  foot = AIR,
  tip = 1.25,
  wide = 10,
  lean = 3.5,
  body = 11,
  mark = "x",
  low = 0,
  rise = 6.5,
}) => {
  const tall = B - top,
    mid = (top + B) / 2;
  const y = B + low - half + (tip === 1.25 ? 0.83 : 0.31);
  const pips = tall - 7;
  const left = 8 - (body + lean) / 2;
  return {
    error:
      shape(diamond(8, y, half), [
        1.25,
        1.25,
        tip,
        1.25,
      ]) + (mark === "x" ? cross(8, y, 1.95) : bang(8, y - 3.4, 4)),
    information:
      shape(box(8 - wide / 2, top, 8 + wide / 2, B), foot) +
      info(8, mid - 3.4, 4),
    success: arch(1.5, top, 14.5, B, rise) + check(8, mid + 0.55),
    warning:
      shape(leaning(left, top, left + body, B, lean), foot) +
      skewed(bang(8, mid - 3.4, 4), 8, mid, lean, tall),
  };
};
export const versions = {
  "1 As tall as a capital, 11.5": {
    signs: set({
      half: 7,
      top: 2.25,
    }),
  },
  "2 A hair taller, 12": {
    signs: set({
      half: 7.2,
      low: 0.25,
      top: 1.75,
    }),
  },
  "3 Taller still, 12.5": {
    signs: set({
      half: 7.4,
      low: 0.5,
      top: 1.25,
    }),
  },
  "4 Every corner round": {
    signs: set({
      foot: 1.25,
      half: 7.2,
      low: 0.25,
      top: 1.75,
    }),
  },
  "5 The point is sharp": {
    signs: set({
      half: 7,
      low: 0.25,
      tip: 0,
      top: 1.75,
    }),
  },
  "6 An exclamation on the point": {
    signs: set({
      half: 7.2,
      low: 0.25,
      mark: "!",
      top: 1.75,
    }),
  },
  "7 Leans more, 21 degrees": {
    signs: set({
      body: 10.25,
      half: 7.2,
      lean: 4.5,
      low: 0.25,
      top: 1.75,
    }),
  },
  "8 Leans as the italic, 9.4": {
    signs: set({
      body: 11.5,
      half: 7.2,
      lean: 2,
      low: 0.25,
      top: 1.75,
    }),
  },
  "9 Information a letter wide": {
    signs: set({
      half: 7.2,
      low: 0.25,
      top: 1.75,
      wide: 8.5,
    }),
  },
  "10 Information as wide as an O": {
    signs: set({
      half: 7.2,
      low: 0.25,
      top: 1.75,
      wide: 11.5,
    }),
  },
  "11 A lower arch": {
    signs: set({
      half: 7.2,
      low: 0.25,
      rise: 5,
      top: 1.75,
    }),
  },
  "12 A higher arch": {
    signs: set({
      half: 7.2,
      low: 0.25,
      rise: 8.5,
      top: 1.75,
    }),
  },
};
