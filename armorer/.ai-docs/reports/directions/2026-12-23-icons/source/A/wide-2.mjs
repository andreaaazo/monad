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
const plateBang = (d, top = 4.25, low = 11.75) =>
  plate(
    d + bar(7.25, top, 1.5, low - top - 3) + bar(7.25, low - 1.5, 1.5, 1.5),
  );
const X = (r) => {
  const k = 1.06;
  return `M8 ${8 - k}L${8 + r - k} ${8 - r}l${k} ${k}L${8 + k} 8l${r - k} ${r - k}l${-k} ${k}L8 ${8 + k}L${8 - r + k} ${8 + r}l${-k} ${-k}L${8 - k} 8L${8 - r} ${8 - r + k}l${k} ${-k}z`;
};
const ROCT =
  "M5.52 1h4.96a1.5 1.5 0 0 1 1.06.44l3.02 3.02a1.5 1.5 0 0 1 .44 1.06v4.96a1.5 1.5 0 0 1-.44 1.06l-3.02 3.02a1.5 1.5 0 0 1-1.06.44H5.52a1.5 1.5 0 0 1-1.06-.44l-3.02-3.02A1.5 1.5 0 0 1 1 10.48V5.52a1.5 1.5 0 0 1 .44-1.06l3.02-3.02A1.5 1.5 0 0 1 5.52 1z";
const okay = ring(6.25) + tick(5.1, 8.2),
  small = ring(5.5) + tick(5.4, 8.15, 0.9);
const tallest =
  `<rect ${s} x="2.75" y="1.75" width="10.5" height="12.5" rx="1.25"/>` +
  eye(4.5, 11.5);
export const versions = {
  "1 full stop, ring": {
    signs: {
      error: plateBang(OCT),
      information: info,
      success: okay,
      warning: warn,
    },
  },
  "2 full stop, soft corners": {
    signs: {
      error: plateBang(ROCT),
      information: info,
      success: okay,
      warning: warn,
    },
  },
  "3 full stop, cross": {
    signs: {
      error: plate(ROCT + X(3.2)),
      information: info,
      success: okay,
      warning: warn,
    },
  },
  "4 full stop, longer mark": {
    signs: {
      error: plateBang(ROCT, 3.75, 12.25),
      information: info,
      success: okay,
      warning: warn,
    },
  },
  "5 full stop, smaller ring": {
    signs: {
      error: plateBang(ROCT),
      information: info,
      success: small,
      warning: warn,
    },
  },
  "6 full stop, bare check": {
    signs: {
      error: plateBang(ROCT),
      information: info,
      success: tick(3.2, 8.4, 1.7),
      warning: warn,
    },
  },
  "7 full stop, cross, bare check": {
    signs: {
      error: plate(ROCT + X(3.2)),
      information: info,
      success: tick(3.2, 8.4, 1.7),
      warning: warn,
    },
  },
  "8 full stop, ring, tall board": {
    signs: {
      error: plateBang(ROCT),
      information: tallest,
      success: okay,
      warning: warn,
    },
  },
};
