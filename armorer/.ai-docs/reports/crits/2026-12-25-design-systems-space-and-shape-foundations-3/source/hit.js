// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const o = [];
  for (const l of [
    ...document.querySelectorAll(".opt"),
  ].slice(0, 4)) {
    const q = l.getBoundingClientRect();
    let n = 0,
      top = null,
      bot = null;
    for (let y = Math.ceil(q.top) - 20; y < q.bottom + 20; y++) {
      const e = document.elementFromPoint(q.left + 60, y);
      if (e && e.closest(".opt") === l) {
        n++;
        top ??= y;
        bot = y;
      }
    }
    const i = l.querySelector("input");
    const was = i.checked;
    o.push([
      l.textContent.trim(),
      {
        answers: n,
        bot,
        box: Math.round(q.height),
        top,
      },
    ]);
  }
  const second = document.querySelectorAll(".opt")[1];
  const q = second.getBoundingClientRect();
  document.elementFromPoint(q.left + 60, q.top + 2).click();
  o.push([
    "click 2 px under its top edge chooses it",
    second.querySelector("input").checked,
  ]);
  return JSON.stringify(o);
})();
