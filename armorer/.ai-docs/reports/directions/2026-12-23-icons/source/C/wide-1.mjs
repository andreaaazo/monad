// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import {
  bang,
  bars,
  box,
  check,
  cross,
  diamond,
  info,
  line,
  shape,
  turned,
} from "./draw.mjs";

const T = 2.25,
  B = 13.75;
const arch = (l, r, top = (r - l) / 2, t = T, b = B) =>
  line(
    `M${l + 0.75} ${b - 0.75}V${t + top}A${(r - l) / 2 - 0.75} ${top - 0.75} 0 0 1 ${r - 0.75} ${t + top}V${b - 0.75}Z`,
  );
const dome = arch(1.5, 14.5) + check(8, 8.6);
const tablet = shape(box(2, T, 14, B)) + info(8, 4.75, 3.75);
const column = shape(box(3.75, T, 12.25, B)) + info(8, 4.75, 3.75);
const square = shape(box(2, T, 14, B)) + check(8, 7.9);
const point = shape(diamond(8, 8, 7));
const triangle =
  shape(
    [
      [
        8,
        1.4,
      ],
      [
        15,
        B,
      ],
      [
        1,
        B,
      ],
    ],
    0.75,
  ) + bang(8, 6, 3, 1);
const bucket =
  shape([
    [
      1,
      T,
    ],
    [
      15,
      T,
    ],
    [
      11.25,
      B,
    ],
    [
      4.75,
      B,
    ],
  ]) + bang(8, 4.6, 3.6);
const lean =
  shape([
    [
      4.25,
      T,
    ],
    [
      15.25,
      T,
    ],
    [
      11.75,
      B,
    ],
    [
      0.75,
      B,
    ],
  ]) +
  `<g transform="translate(8 8) skewX(-17) translate(-8 -8)">${bang(8, 4.9, 3.5)}</g>`;
const plinth = shape([
  [
    3.75,
    T,
  ],
  [
    12.25,
    T,
  ],
  [
    15,
    B,
  ],
  [
    1,
    B,
  ],
]);
const half = line(
  `M1.75 ${B - 0.75}C1.75 ${T + 0.75 - 1.6} 14.25 ${T + 0.75 - 1.6} 14.25 ${B - 0.75}Z`,
);
export const versions = {
  "1 Three stand, one on its point": {
    signs: {
      error: point + bang(8, 4.7, 3.6),
      information: tablet,
      success: dome,
      warning: triangle,
    },
  },
  "2 The same, a cross in the error": {
    signs: {
      error: point + cross(8, 8, 1.7),
      information: tablet,
      success: dome,
      warning: triangle,
    },
  },
  "3 Upright, leaning, on its point": {
    signs: {
      error: point + cross(8, 8, 1.7),
      information: tablet,
      success: dome,
      warning: lean,
    },
  },
  "4 The base narrows": {
    signs: {
      error: point + cross(8, 8, 1.7),
      information: tablet,
      success: dome,
      warning: bucket,
    },
  },
  "5 One square in three poses": {
    signs: {
      error: point + cross(8, 8, 1.7),
      information: column,
      success: square,
      warning: lean,
    },
  },
  "6 On a plinth": {
    signs: {
      error: point + bang(8, 4.7, 3.6),
      information: column,
      success: plinth + check(8, 8.6),
      warning: bucket,
    },
  },
  "7 The base is cut": {
    signs: {
      error: line(`M4.5 13H2.75V3H13.25V13H11.5`) + bang(8, 5, 4),
      information: tablet,
      success: dome,
      warning: triangle,
    },
  },
  "8 The base is open": {
    signs: {
      error: line(`M2.75 13.75V3H13.25V13.75`) + cross(8, 8.6, 2),
      information: column,
      success: dome,
      warning: triangle,
    },
  },
  "9 Sunk under the line": {
    signs: {
      error: shape(box(2, T + 2.25, 14, 16)) + cross(8, 10.2, 2),
      information: column,
      success: dome,
      warning: triangle,
    },
  },
  "10 Tipped, not turned": {
    signs: {
      error:
        shape(turned(box(2.6, 2.6, 13.4, 13.4), 20, 8, 8)) + cross(8, 8, 2),
      information: tablet,
      success: dome,
      warning: triangle,
    },
  },
  "11 A foot wider than the body": {
    signs: {
      error: shape(box(2.5, T, 13.5, B)) + cross(8, 8, 2),
      information: line("M1 13H15M3.75 13V3H12.25V13") + info(8, 5, 3),
      success:
        line("M1 13H15M2.75 13V8.2A5.25 5.2 0 0 1 13.25 8.2V13") +
        check(8, 8.4, 0.85),
      warning: line("M1 13H15M3.4 13L8 3.4L12.6 13") + bang(8, 7, 2.2, 0.9),
    },
  },
  "12 Marks alone, with or without the line": {
    signs: {
      error: cross(8, 8, 5),
      information:
        line("M4.5 13H11.5M5 6.75H8V13") +
        bars([
          7.25,
          2.25,
          1.5,
          2,
        ]),
      success: line("M2 13H14M3 6.8l3.4 3.4l6.6-7.4"),
      warning:
        line("M2 13H14") +
        bars(
          [
            7.25,
            2.25,
            1.5,
            5,
          ],
          [
            7.25,
            8.75,
            1.5,
            1.75,
          ],
        ),
    },
  },
  "13 Falls on a point, no top": {
    signs: {
      error:
        shape(
          [
            [
              1,
              T,
            ],
            [
              15,
              T,
            ],
            [
              8,
              15,
            ],
          ],
          0.75,
        ) + bang(8, 4.6, 3, 1),
      information: column,
      success: dome,
      warning: lean,
    },
  },
  "14 Half round, tablet, leaning": {
    signs: {
      error: point + cross(8, 8, 1.7),
      information: tablet,
      success: half + check(8, 9),
      warning: lean,
    },
  },
  "15 A narrow foot under a house": {
    signs: {
      error: point + cross(8, 8, 1.7),
      information: tablet,
      success: dome,
      warning:
        shape([
          [
            2,
            T,
          ],
          [
            14,
            T,
          ],
          [
            14,
            8.5,
          ],
          [
            10.75,
            B,
          ],
          [
            5.25,
            B,
          ],
          [
            2,
            8.5,
          ],
        ]) + bang(8, 4.6, 3.6),
    },
  },
  "16 Leaning, letter wide": {
    signs: {
      error: shape(diamond(8, 8, 7), 0.5) + bang(8, 4.7, 3.6),
      information: column,
      success: arch(2, 14) + check(8, 8.6),
      warning:
        shape([
          [
            5,
            T,
          ],
          [
            13.75,
            T,
          ],
          [
            11,
            B,
          ],
          [
            2.25,
            B,
          ],
        ]) +
        `<g transform="translate(8 8) skewX(-13.4) translate(-8 -8)">${bang(8, 4.9, 3.5)}</g>`,
    },
  },
};
