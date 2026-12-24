// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { arc, bang, disc, eye, fill, line, poly, rect } from "./geometry.mjs";

const cross = (h, k = 0.75 * Math.SQRT2) =>
  poly(
    [
      [
        8,
        8 - k,
      ],
      [
        8 + h - k,
        8 - h,
      ],
      [
        8 + h,
        8 - h + k,
      ],
      [
        8 + k,
        8,
      ],
      [
        8 + h,
        8 + h - k,
      ],
      [
        8 + h - k,
        8 + h,
      ],
      [
        8,
        8 + k,
      ],
      [
        8 - h + k,
        8 + h,
      ],
      [
        8 - h,
        8 + h - k,
      ],
      [
        8 - k,
        8,
      ],
      [
        8 - h,
        8 - h + k,
      ],
      [
        8 - h + k,
        8 - h,
      ],
    ],
    0,
  );
export const signs = {
  error: fill(rect(1, 1, 14, 14, 2), cross(3.6)),
  information: fill(disc(7), disc(5.5), eye(4, 5, 1.5)),
  success: fill(
    arc(7, -15, 225),
    line([
      [
        4.7,
        7.3,
      ],
      [
        7.3,
        10,
      ],
      [
        13.3,
        2.7,
      ],
    ]),
  ),
  warning: fill(
    poly(
      [
        [
          8,
          0.2,
        ],
        [
          15.25,
          15,
        ],
        [
          0.75,
          15,
        ],
      ],
      0.75,
    ),
    bang(5.5, 4.25, 1.5),
  ),
};
