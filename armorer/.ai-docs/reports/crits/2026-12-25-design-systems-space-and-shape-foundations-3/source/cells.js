// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const o = [];
  for (const t of document.querySelectorAll("table")) {
    const rows = [
      ...t.tBodies,
    ].flatMap((b) => [
      ...b.rows,
    ]);
    if (rows.length < 2) continue;
    const box = (c) => {
      const g = document.createRange();
      g.selectNodeContents(c);
      return g.getBoundingClientRect();
    };
    const a = [
        ...rows[0].cells,
      ].map(box),
      b = [
        ...rows[1].cells,
      ].map(box);
    o.push({
      across: a.slice(1).map((q, i) => Math.round(q.left - a[i].right)),
      down: Math.round(b[1].top - a[1].bottom),
    });
  }
  return JSON.stringify(o);
})();
