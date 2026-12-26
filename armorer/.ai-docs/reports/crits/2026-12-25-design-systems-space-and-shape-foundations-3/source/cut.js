// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const c = [
    ...document.querySelectorAll("[data-cover]"),
  ].find((e) => e.matches(":popover-open,:modal"));
  const b = c.getBoundingClientRect();
  const cut = [],
    gone = [];
  const w = document.createTreeWalker(
    document.querySelector(".page main") ?? document.querySelector(".page"),
    NodeFilter.SHOW_TEXT,
  );
  let n;
  while ((n = w.nextNode())) {
    if (n.parentElement.closest("[data-cover]")) continue;
    const blank = !!n.parentElement.closest("[data-blank]");
    const op = blank
      ? getComputedStyle(n.parentElement.closest("[data-blank]")).opacity
      : "1";
    for (const m of n.textContent.matchAll(/\S+/g)) {
      const g = document.createRange();
      g.setStart(n, m.index);
      g.setEnd(n, m.index + m[0].length);
      const q = g.getBoundingClientRect();
      if (!q.width || q.bottom < 0 || q.top > innerHeight) continue;
      const x = Math.min(q.right, b.right) - Math.max(q.left, b.left),
        y = Math.min(q.bottom, b.bottom) - Math.max(q.top, b.top);
      const over = x > 1 && y > 4;
      const whole =
        q.left >= b.left - 1 &&
        q.right <= b.right + 1 &&
        q.top >= b.top - 4 &&
        q.bottom <= b.bottom + 4;
      if (op === "0" && !over) gone.push(m[0]);
      if (op !== "0" && over && !whole) cut.push(m[0]);
    }
  }
  return JSON.stringify({
    box: [
      b.left,
      b.top,
      b.right,
      b.bottom,
    ].map(Math.round),
    cut,
    gone: gone.length,
    goneWords: gone.slice(0, 14),
  });
})();
