// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
() => ({
  active: matchMedia("(forced-colors: active)").matches,
  icons: [
    ...new Set(
      [
        ...document.querySelectorAll(".icon"),
      ]
        .filter((s) => getComputedStyle(s).visibility !== "hidden")
        .map((s) => {
          const p = s.parentElement;
          return `${s.closest("button, a, .state, .box, th")?.tagName ?? "?"} icon ${getComputedStyle(s).color} word ${getComputedStyle(p).color}`;
        }),
    ),
  ],
});
