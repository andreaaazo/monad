// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
JSON.stringify(
  (() => {
    const box = (e) => {
      const r = e.getBoundingClientRect();
      return [
        r.top,
        r.bottom,
      ].map(Math.round);
    };
    const menu = document.querySelector("#menu");
    const m = menu.getBoundingClientRect();
    const row = document.querySelector(".leads");
    const under = [
      ...document.querySelectorAll("[data-whole]"),
    ].filter((e) => {
      const r = e.getBoundingClientRect();
      return (
        !e.querySelector("[data-whole]") &&
        r.left < m.right &&
        r.right > m.left &&
        r.top < m.bottom &&
        r.bottom > m.top &&
        !e.closest("[data-blank]")
      );
    });
    return {
      blank: [
        ...document.querySelectorAll("[data-blank]"),
      ].map((e) => e.textContent.trim().slice(0, 14)),
      entries: [
        ...menu.querySelectorAll(".item"),
      ].map(box),
      firstSeen: row.querySelector(".btn").checkVisibility({
        opacityProperty: true,
        visibilityProperty: true,
      }),
      menu: box(menu),
      row: box(row),
      stillUnder: under.map((e) => e.textContent.trim().slice(0, 14)),
      window: innerHeight,
    };
  })(),
);
