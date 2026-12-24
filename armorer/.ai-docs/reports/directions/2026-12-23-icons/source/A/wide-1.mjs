// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const s = 'stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"';
const bar = (x, y, w, h) => `M${x} ${y}h${w}v${h}h${-w}z`;
const bang = (top, low) =>
  `<path fill="currentColor" d="${bar(7.25, top, 1.5, low - top - 2.5)}${bar(7.25, low - 1.5, 1.5, 1.5)}"/>`;
const eye = (top, low, x = 7.25) =>
  `<path fill="currentColor" d="${bar(x, top, 1.5, 1.5)}${bar(x, top + 2.5, 1.5, low - top - 2.5)}"/>`;
const cross = (c, r) =>
  `<path ${s} d="M${c - r} ${8 - r}l${2 * r} ${2 * r}M${c + r} ${8 - r}l${-2 * r} ${2 * r}"/>`;
const tick = (x, y, k = 1) =>
  `<path ${s.replace(' stroke-linejoin="round"', "")} d="M${x} ${y}l${2 * k} ${2 * k} ${3.8 * k} ${-4.2 * k}"/>`;
const p = (d) => `<path ${s} d="${d}"/>`;
const oct = p("M5.4 1.75h5.2l3.65 3.65v5.2l-3.65 3.65H5.4L1.75 10.6V5.4z");
const oct2 = p("M4.6 1.75h6.8l2.85 2.85v6.8l-2.85 2.85H4.6l-2.85-2.85V4.6z");
const tri = p("M8 1.9l6.35 11.85H1.65z");
const give = p("M8 14.1L1.65 2.25h12.7z");
const sq = `<rect ${s} x="1.75" y="1.75" width="12.5" height="12.5" rx="1.25"/>`;
const tall = `<rect ${s} x="3.25" y="1.25" width="9.5" height="13.5" rx="1.25"/>`;
const flat = `<rect ${s} x="1.25" y="3.25" width="13.5" height="9.5" rx="1.25"/>`;
const ring = (r) => `<circle ${s} cx="8" cy="8" r="${r}"/>`;
const dia = p("M8 1.1L14.9 8 8 14.9 1.1 8z");
const go = p("M1.5 2.75h7.6L14.5 8l-5.4 5.25H1.5z");
const go2 = p("M1.5 3.25h9L14.75 8l-4.25 4.75h-9z");
const plate = (d) => `<path fill="currentColor" fill-rule="evenodd" d="${d}"/>`;
const OCT = "M5.1 1h5.8L15 5.1v5.8L10.9 15H5.1L1 10.9V5.1z";
const warn = tri + bang(5.75, 11.75);
const info = sq + eye(4.5, 11.5);
export const versions = {
  "1 the drafts: octagon, triangle, circle, square": {
    signs: {
      error: oct + bang(4.5, 11.5),
      information: info,
      success: ring(6.25) + tick(5.1, 8.2),
      warning: warn,
    },
  },
  "2 the cross in the octagon": {
    signs: {
      error: oct + cross(8, 2.3),
      information: info,
      success: ring(6.25) + tick(5.1, 8.2),
      warning: warn,
    },
  },
  "3 smaller ring for what is well": {
    signs: {
      error: oct + cross(8, 2.3),
      information: info,
      success: ring(5) + tick(5.7, 8.1, 0.8),
      warning: warn,
    },
  },
  "4 an octagon that is nearly a square": {
    signs: {
      error: oct2 + bang(4.5, 11.5),
      information: tall + eye(4.25, 11.75),
      success: ring(6.25) + tick(5.1, 8.2),
      warning: warn,
    },
  },
  "5 no entry: a ring with a cross": {
    signs: {
      error: ring(6.25) + cross(8, 2.3),
      information: info,
      success: dia + tick(5.2, 8.2, 0.95),
      warning: warn,
    },
  },
  "6 give way: the triangle upside down": {
    signs: {
      error: give + bang(3.75, 9.75),
      information: info,
      success: ring(6.25) + tick(5.1, 8.2),
      warning: warn,
    },
  },
  "7 priority road for what is well": {
    signs: {
      error: oct + bang(4.5, 11.5),
      information: info,
      success: dia + tick(5.2, 8.2, 0.95),
      warning: warn,
    },
  },
  "8 priority road, cross": {
    signs: {
      error: oct + cross(8, 2.3),
      information: info,
      success: dia + tick(5.2, 8.2, 0.95),
      warning: warn,
    },
  },
  "9 direction plate: go on": {
    signs: {
      error: oct + bang(4.5, 11.5),
      information: info,
      success: go + tick(3.9, 8.2, 0.95),
      warning: warn,
    },
  },
  "10 direction plate, cross": {
    signs: {
      error: oct + cross(8, 2.3),
      information: info,
      success: go + tick(3.9, 8.2, 0.95),
      warning: warn,
    },
  },
  "11 low plate, tall information": {
    signs: {
      error: oct + cross(8, 2.3),
      information: tall + eye(4.25, 11.75),
      success: go2 + tick(4.2, 8.1, 0.95),
      warning: warn,
    },
  },
  "12 the stop sign as it is: a full plate": {
    signs: {
      error: plate(
        OCT + bar(7.25, 4.25, 1.5, 4.5) + bar(7.25, 10.25, 1.5, 1.5),
      ),
      information: info,
      success: go + tick(3.9, 8.2, 0.95),
      warning: warn,
    },
  },
  "13 the road has no sign for all is well": {
    signs: {
      error: oct + cross(8, 2.3),
      information: info,
      success: tick(3.2, 8.4, 1.7),
      warning: warn,
    },
  },
  "14 wide information, direction plate": {
    signs: {
      error: oct + bang(4.5, 11.5),
      information: flat + eye(4.75, 11.25),
      success: go2 + tick(4.2, 8.1, 0.95),
      warning: warn,
    },
  },
  "15 tall information, direction plate": {
    signs: {
      error: oct + bang(4.5, 11.5),
      information: tall + eye(4.25, 11.75),
      success: go + tick(3.9, 8.2, 0.95),
      warning: warn,
    },
  },
  "16 four full plates": {
    signs: {
      error: plate(
        OCT + bar(7.25, 4.25, 1.5, 4.5) + bar(7.25, 10.25, 1.5, 1.5),
      ),
      information: plate(
        "M3 1h10a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H3a2 2 0 0 1-2-2V3a2 2 0 0 1 2-2z" +
          bar(7.25, 4.25, 1.5, 1.5) +
          bar(7.25, 6.75, 1.5, 5),
      ),
      success: plate(
        "M1 2h8.4L15.4 8l-6 6H1z" +
          "M3.6 8.3l1.06-1.06L6.1 8.7l3.3-3.7 1.12 1L6.15 10.9z",
      ),
      warning: plate(
        "M8 .6L15.2 14.3H.8z" +
          bar(7.25, 5.75, 1.5, 3.75) +
          bar(7.25, 10.75, 1.5, 1.5),
      ),
    },
  },
};
