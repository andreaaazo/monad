// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
JSON.stringify(
  (() => {
    const q = (s) => document.querySelector(s).getBoundingClientRect();
    const menu = q("#menu"),
      row = q(".leads"),
      first = q(".leads > .btn");
    const meets = (a, b) =>
      a.left < b.right &&
      b.left < a.right &&
      a.top < b.bottom &&
      b.top < a.bottom;
    return {
      clear: !meets(menu, row),
      first: getComputedStyle(document.querySelector(".leads > .btn")).opacity,
      gap: Math.round(Math.max(menu.top - row.bottom, row.top - menu.bottom)),
      inside:
        menu.left >= 0 &&
        menu.right <= innerWidth &&
        menu.top >= 0 &&
        menu.bottom <= innerHeight,
      margin: Math.round(Math.min(menu.left, innerWidth - menu.right)),
      side: menu.top > row.top ? "under" : "over",
    };
  })(),
);
