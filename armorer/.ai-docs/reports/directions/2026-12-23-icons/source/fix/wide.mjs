// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { readFileSync } from "node:fs";
import {
  arc,
  bang,
  disc,
  eye,
  fill,
  line,
  poly,
  rect,
} from "../B/draw/geometry.mjs";
import * as d from "../C/draw.mjs";
import { BASE, STANDS, TOP } from "../C/signs.mjs";

const {
  A: a,
  B: b,
  C: c,
} = JSON.parse(readFileSync(new URL("judged.json", import.meta.url), "utf8"));
const c45 = 7 * Math.tan(Math.PI / 8);
const oct = (r) =>
  poly(
    [
      [
        8 - c45,
        1,
      ],
      [
        8 + c45,
        1,
      ],
      [
        15,
        8 - c45,
      ],
      [
        15,
        8 + c45,
      ],
      [
        8 + c45,
        15,
      ],
      [
        8 - c45,
        15,
      ],
      [
        1,
        8 + c45,
      ],
      [
        1,
        8 - c45,
      ],
    ],
    r,
  );
const X = (h) => {
  const k = 0.75 * Math.SQRT2;
  return `M8 ${8 - k}L${8 + h - k} ${8 - h}L${8 + h} ${8 - h + k}L${8 + k} 8L${8 + h} ${8 + h - k}L${8 + h - k} ${8 + h}L8 ${8 + k}L${8 - h + k} ${8 + h}L${8 - h} ${8 + h - k}L${8 - k} 8L${8 - h} ${8 - h + k}L${8 - h + k} ${8 - h}Z`;
};
const frame =
  '<path stroke="currentColor" stroke-width="1.5" stroke-linejoin="round" d="M8 1.9l6.35 11.85H1.65z"/>';
const warn = (top, bar, gap) => frame + fill(bang(top, bar, gap));
const board = (w, h, r) =>
  `<rect stroke="currentColor" stroke-width="1.5" x="${8 - w / 2 + 0.75}" y="${8 - h / 2 + 0.75}" width="${w - 1.5}" height="${h - 1.5}" rx="${r}"/>`;
const ck = [
  [
    4.2,
    5.2,
  ],
  [
    7.2,
    8.3,
  ],
  [
    12.8,
    1.5,
  ],
];
const mid = [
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
];
const ring = (from, to, pts = ck) => fill(arc(7, from, to), line(pts));
export const versions = {
  "A0 as judged": {
    signs: a,
  },
  "A1 sharp octagon": {
    signs: {
      ...a,
      error: fill(oct(0), X(3.2)),
      warning: warn(6.5, 3, 1.25),
    },
  },
  "A2 corner .5": {
    signs: {
      ...a,
      error: fill(oct(0.5), X(3.2)),
      warning: warn(6.25, 3.25, 1),
    },
  },
  "A3 corner .5, wide board": {
    signs: {
      ...a,
      error: fill(oct(0.5), X(3.2)),
      information: board(15, 12, 1.25) + fill(eye(4.75, 3.75, 1)),
      warning: warn(6.5, 3, 1.25),
    },
  },
  "B0 as judged": {
    signs: b,
  },
  "B1 cross, half ring": {
    signs: {
      ...b,
      error: fill(rect(1, 1, 14, 14, 2), X(3.6)),
    },
  },
  "B2 cross, ring 240": {
    signs: {
      ...b,
      error: fill(rect(1, 1, 14, 14, 2), X(3.6)),
      success: ring(-15, 225, mid),
    },
  },
  "B3 cross, ring 270": {
    signs: {
      ...b,
      error: fill(rect(1, 1, 14, 14, 2), X(3.6)),
      success: ring(-10, 260, mid),
    },
  },
  "B4 cross, ring 300": {
    signs: {
      ...b,
      error: fill(rect(1, 1, 14, 14, 2), X(3.6)),
      success: ring(-10, 290, mid),
    },
  },
  "C0 as judged": {
    signs: c,
  },
  "C1 cross 1.75, page 11": {
    signs: {
      ...c,
      error:
        d.shape(
          d.diamond(8, 7.5, 10.5 / Math.SQRT2),
          [
            1.25,
            1.25,
            0,
            1.25,
          ],
        ) + d.cross(8, 7.5, 1.7),
      information:
        d.shape(d.box(2.5, TOP, 13.5, BASE), STANDS) + d.info(8, 4.25, 4),
    },
  },
  "C2 cross 1.5": {
    signs: {
      ...c,
      error:
        d.shape(
          d.diamond(8, 7.5, 10.5 / Math.SQRT2),
          [
            1.25,
            1.25,
            0,
            1.25,
          ],
        ) + d.cross(8, 7.5, 1.5),
      information:
        d.shape(d.box(2.5, TOP, 13.5, BASE), STANDS) + d.info(8, 4.25, 4),
    },
  },
};
