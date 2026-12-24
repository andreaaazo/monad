// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const out = [];
  let all = 0;
  for (const e of document.querySelectorAll(
    "p,figcaption,.d-foot,.d-name,.d-range,li,h1,h2,h3,span,td,th",
  )) {
    if (
      [
        ...e.children,
      ].some((c) =>
        [
          "P",
          "DIV",
          "TABLE",
          "FIGURE",
        ].includes(c.tagName),
      )
    )
      continue;
    if (e.closest("[hidden],.sr,.visually-hidden")) continue;
    const w = document.createTreeWalker(e, NodeFilter.SHOW_TEXT);
    const words = [];
    let n;
    while ((n = w.nextNode())) {
      const re = /[^ \n]+/g;
      let m;
      while ((m = re.exec(n.data))) {
        const r = document.createRange();
        r.setStart(n, m.index);
        r.setEnd(n, m.index + m[0].length);
        const b = r.getClientRects()[0];
        if (b && b.width > 1)
          words.push([
            m[0],
            Math.round(b.top),
          ]);
      }
    }
    if (words.length < 3) continue;
    const lines = [];
    for (const [t, y] of words) {
      if (!lines.length || Math.abs(lines.at(-1).y - y) > 8)
        lines.push({
          t: [
            t,
          ],
          y,
        });
      else lines.at(-1).t.push(t);
    }
    if (lines.length < 2) continue;
    all++;
    const L = lines.at(-1).t;
    if (L.length === 1 && !L[0].includes("\u00a0"))
      out.push(
        e.tagName +
          "." +
          e.className +
          ": …" +
          lines.at(-2).t.slice(-3).join(" ") +
          " / " +
          L[0],
      );
  }
  return JSON.stringify({
    all,
    n: out.length,
    out: [
      ...new Set(out),
    ],
  });
})();
