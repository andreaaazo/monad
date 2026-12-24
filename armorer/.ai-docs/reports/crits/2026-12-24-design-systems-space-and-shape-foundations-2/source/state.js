// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
JSON.stringify(
  (() => {
    const menu = document.querySelector("#menu");
    const m = menu.getBoundingClientRect();
    const e = document.activeElement.getBoundingClientRect();
    return {
      log: window.told ?? [],
      menu: [
        m.top,
        m.bottom,
      ].map(Math.round),
      on: [
        e.top,
        e.bottom,
      ].map(Math.round),
      page: Math.round(scrollY),
      top: menu.scrollTop,
    };
  })(),
);
