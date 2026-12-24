// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const clamp = (v) => Math.min(1, Math.max(0, v));
const smooth = (t) => {
  const c = clamp(t);
  return c * c * c * (c * (c * 6 - 15) + 10);
};
const out = (t) => 1 - (1 - clamp(t)) ** 3.2;
const wave = (share, delay, ease = out) => ease((share - delay * 0.45) / 0.55);
const tail = (share) => smooth((share - 0.82) / 0.18);
const place = (row, count, letter) =>
  letter === "A" ? row / 27 : (row - 28) / Math.max(1, count - 29);
export const versions = {
  "1  Every line at once, slow at the end": (s) => ({
    line: () => ({
      lift: out(s / 0.85),
    }),
    picture: tail(s),
  }),
  "2  Every line at once, slow at both ends": (s) => ({
    line: () => ({
      lift: smooth(s / 0.9),
    }),
    picture: tail(s),
  }),
  "3  From the top line to the last": (s) => ({
    line: (r, c, l) => ({
      lift: wave(s, clamp(place(r, c, l))),
    }),
    picture: tail(s),
  }),
  "4  From the bottom line to the first": (s) => ({
    line: (r, c, l) => ({
      lift: wave(s, 1 - clamp(place(r, c, l))),
    }),
    picture: tail(s),
  }),
  "5  First the A, then the Z": (s) => ({
    line: (r, c, l) => ({
      lift: wave(s, l === "A" ? 0 : 1),
    }),
    picture: tail(s),
  }),
  "6  From the middle to the edges": (s) => ({
    line: (r, c, l) => ({
      lift: wave(s, Math.abs(2 * clamp(place(r, c, l)) - 1)),
    }),
    picture: tail(s),
  }),
  "7  The gaps close first, the light comes after": (s) => ({
    line: () => ({
      lift: out(s / 0.6),
      light: smooth((s - 0.45) / 0.4),
    }),
    picture: smooth((s - 0.6) / 0.4),
  }),
  "8  One line at a time, each past the last": (s) => ({
    line: (r, c) => ({
      lift: out((s - (r / c) * 0.75) / 0.2),
    }),
    picture: tail(s),
  }),
};
