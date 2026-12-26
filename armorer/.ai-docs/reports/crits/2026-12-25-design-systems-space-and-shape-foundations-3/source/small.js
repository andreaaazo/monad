// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const b = (e) => {
    const g = document.createRange();
    g.selectNodeContents(e);
    const q = g.getBoundingClientRect();
    return [
      Math.round(q.left),
      Math.round(q.top + scrollY),
      Math.round(q.right),
      Math.round(q.bottom + scrollY),
    ];
  };
  return JSON.stringify({
    items: [
      ...document.querySelectorAll(
        "main h2,main legend,main label,main button",
      ),
    ]
      .slice(0, 16)
      .map((e) => [
        e.textContent.trim().slice(0, 22),
        ...b(e),
      ]),
    monad: b(document.querySelector(".top a")),
  });
})();
