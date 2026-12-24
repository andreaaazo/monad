// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
JSON.stringify(
  (() => {
    const b = (s) => {
      const r = document.querySelector(s).getBoundingClientRect();
      return [
        r.top,
        r.bottom,
      ].map(Math.round);
    };
    return {
      atScroll: window.sc,
      blank: [
        ...document.querySelectorAll("[data-blank]"),
      ].map((e) => e.textContent.trim().slice(0, 12)),
      frames: window.fr,
      menu: b("#menu"),
      row: b(".leads"),
      y: scrollY,
    };
  })(),
);
