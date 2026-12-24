// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const out = [];
  for (const p of document.querySelectorAll(
    ".text > p, .text li > p, .proof",
  )) {
    const w = document.createTreeWalker(p, 4),
      r = document.createRange(),
      rows = [];
    let t;
    while ((t = w.nextNode()))
      for (let i = 0; i < t.length; i++) {
        r.setStart(t, i);
        r.setEnd(t, i + 1);
        const b = r.getClientRects()[0];
        if (!b) continue;
        const y = (b.top + b.bottom) / 2;
        const last = rows.at(-1);
        if (last && Math.abs(last.y - y) < 8) last.s += t.data[i];
        else
          rows.push({
            s: t.data[i],
            y,
          });
      }
    for (const x of rows.slice(0, -1)) out.push(x.s.trim().length);
  }
  out.sort((a, b) => a - b);
  return JSON.stringify({
    least: out[0],
    median: out[out.length >> 1],
    most: out.at(-1),
    n: out.length,
  });
})();
