// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

(() =>
  JSON.stringify(
    [
      ...document.querySelectorAll(".areas > .opt"),
    ].map((e) => {
      const q = e.getBoundingClientRect();
      return [
        e.textContent.trim().slice(0, 24),
        Math.round(q.top + scrollY),
        Math.round(q.bottom + scrollY),
        Math.round(q.height),
      ];
    }),
  ))();
