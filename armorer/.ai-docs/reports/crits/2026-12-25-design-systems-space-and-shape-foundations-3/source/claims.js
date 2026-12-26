// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

(() =>
  JSON.stringify(
    [
      ...document.querySelectorAll(".page .claim, .page main h2"),
    ].map((e) => {
      const g = document.createRange();
      g.selectNodeContents(e);
      return [
        e.textContent.trim().slice(0, 30),
        e.className,
        Math.round(g.getBoundingClientRect().width),
      ];
    }),
  ))();
