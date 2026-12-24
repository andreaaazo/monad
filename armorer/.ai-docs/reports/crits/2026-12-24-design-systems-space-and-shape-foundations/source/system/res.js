// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const R = (e) => {
    const g = document.createRange();
    g.selectNodeContents(e);
    const r = [
      ...g.getClientRects(),
    ].filter((q) => q.width > 1);
    const lh = parseFloat(getComputedStyle(e).lineHeight);
    const m = r.map((q) => (q.top + q.bottom) / 2);
    return {
      b: Math.max(...m) + lh / 2,
      l: Math.min(...r.map((q) => q.left)),
      r: Math.max(...r.map((q) => q.right)),
      t: Math.min(...m) - lh / 2,
    };
  };
  const d = (a, b) =>
    Math.round(
      10 *
        Math.hypot(
          Math.max(0, a.l - b.r, b.l - a.r),
          Math.max(0, a.t - b.b, b.t - a.b),
        ),
    ) / 10;
  const [h1, h2] = [
      ...document.querySelectorAll(".run.on .head"),
    ],
    g1 = h1.nextElementSibling,
    g2 = h2.nextElementSibling;
  const A = [
      h1,
      g1,
    ].map(R),
    B = [
      h2,
      g2,
    ].map(R);
  return JSON.stringify({
    between: Math.min(...A.flatMap((a) => B.map((b) => d(a, b)))),
    got_got: d(A[1], B[1]),
    head_head: d(A[0], B[0]),
    inside1: d(A[0], A[1]),
    inside2: d(B[0], B[1]),
  });
})();
