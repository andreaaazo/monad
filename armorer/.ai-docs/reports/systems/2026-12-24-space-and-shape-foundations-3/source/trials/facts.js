// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
JSON.stringify(
  (() => {
    const y = (s) => {
      const e = document.querySelector(s);
      if (!e) return null;
      const q = e.getBoundingClientRect();
      return [
        Math.round(q.top + scrollY),
        Math.round(q.bottom + scrollY),
      ];
    };
    return {
      action: y(".btn.first"),
      blank: [
        ...document.querySelectorAll("[data-blank]"),
      ].map((e) =>
        (
          e.querySelector("h1,h2,h3,legend,button")?.textContent ??
          e.textContent
        )
          .trim()
          .slice(0, 40),
      ),
      chosen: y(".run.on") ?? y(".run:has(> input:checked)"),
      duo: y(".duo"),
      height: document.documentElement.scrollHeight,
      row: y(".run"),
      text: y(".part .text"),
      title: y("h1"),
    };
  })(),
);
