// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const o = [];
  const ps = [
    ...document.querySelectorAll(".text li"),
  ];
  for (const l of ps) {
    const n = l.nextElementSibling;
    if (!n) continue;
    const a = [
        ...l.querySelectorAll("p"),
      ].at(-1),
      b = n.querySelector("p");
    const lines = (e) => Math.round(e.getBoundingClientRect().height / 28);
    const g = Math.round(
      b.getBoundingClientRect().top - a.getBoundingClientRect().bottom,
    );
    if (a === l.lastElementChild)
      o.push([
        g,
        lines(a),
        lines(b),
        a.textContent.slice(0, 34),
      ]);
  }
  const e = document.querySelector(".part .text");
  return JSON.stringify({
    left: e.getBoundingClientRect().left,
    measure: e.getBoundingClientRect().width,
    o,
  });
})();
