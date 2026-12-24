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

const T = 1.75,
  B = 13.75,
  MID = 7.75,
  TALL = 12;
const AIR = [
  1.25,
  1.25,
  0,
  0,
];
const rest = ({
  lean = 4,
  body = 10.75,
  wide = 9,
  side = 1.75,
  top = 4.5,
  stem = 3.75,
}) => ({
  information:
    shape(box(8 - wide / 2, T, 8 + wide / 2, B), AIR) + info(8, top, stem),
  success: arch(side, T, 16 - side, B, 8 - side) + check(8, MID + 0.55),
  warning:
    shape(
      leaning(8 - (body + lean) / 2, T, 8 - (body + lean) / 2 + body, B, lean),
      AIR,
    ) + skewed(bang(8, top, stem), 8, MID, lean, TALL),
});
const error = (y, half, tip, arm) =>
  shape(diamond(8, y, half), [
    1.25,
    1.25,
    tip,
    1.25,
  ]) + cross(8, y, arm);
export const versions = {
  "1 Point round": {
    signs: {
      error: error(7.6, 7.6, 1.25, 2.1),
      ...rest({}),
    },
  },
  "2 Point tight, high": {
    signs: {
      error: error(7.25, 7.5, 0, 2.05),
      ...rest({}),
    },
  },
  "3 Point tight, on the pixels": {
    signs: {
      error: error(7.55, 7.35, 0, 2),
      ...rest({}),
    },
  },
  "4 The same, larger": {
    signs: {
      error: error(7.55, 7.6, 0, 2.1),
      ...rest({
        wide: 10.5,
      }),
    },
  },
  "5 A wider cross": {
    signs: {
      error: error(7.55, 7.5, 0, 2.25),
      ...rest({
        body: 10.25,
        lean: 4.5,
      }),
    },
  },
  "6 A smaller cross": {
    signs: {
      error: error(7.55, 7.5, 0, 1.9),
      ...rest({
        body: 10.5,
        lean: 4.5,
        stem: 4,
        top: 4.25,
      }),
    },
  },
  "7 Marks taller": {
    signs: {
      error: error(7.55, 7.5, 0, 2),
      ...rest({
        body: 11,
        lean: 4,
        stem: 4.25,
        top: 4.25,
      }),
    },
  },
  "8 Marks lower": {
    signs: {
      error: error(7.5, 7.5, 0, 2),
      ...rest({
        body: 11,
        lean: 4,
        stem: 3.5,
        top: 4.75,
      }),
    },
  },
};
