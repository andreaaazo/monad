// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const r = (n) => Math.round(n * 10) / 10;
  const vis = (e) => {
    const q = e.getBoundingClientRect();
    return (
      q.width &&
      q.height &&
      getComputedStyle(e).visibility !== "hidden" &&
      !e.closest("[data-blank]")
    );
  };
  const inWin = (e) => {
    const q = e.getBoundingClientRect();
    return q.top >= 0 && q.bottom <= innerHeight;
  };
  const page = document.querySelector(".page");
  const out = {
    full: document.documentElement.scrollHeight,
    w: innerWidth,
  };
  const p = page.querySelector(".text p, .proof, .run p");
  if (p) {
    const q = p.getBoundingClientRect();
    out.text = {
      freeRight: r(innerWidth - q.right),
      w: r(q.width),
      x: r(q.left),
    };
  }
  out.headings = [
    ...page.querySelectorAll("h1,h2,legend"),
  ].map((h) => {
    const g = document.createRange();
    g.selectNodeContents(h);
    const q = g.getBoundingClientRect();
    return [
      h.textContent.trim().slice(0, 28),
      r(q.left),
      r(q.right),
      r(q.top + scrollY),
    ];
  });
  const chars = [];
  for (const e of page.querySelectorAll(".text p, .proof")) {
    const walker = document.createTreeWalker(e, NodeFilter.SHOW_TEXT);
    let y = null,
      n = 0;
    while (walker.nextNode()) {
      const t = walker.currentNode;
      for (let i = 0; i < t.length; i++) {
        const g = document.createRange();
        g.setStart(t, i);
        g.setEnd(t, i + 1);
        const q = g.getClientRects()[0];
        if (!q) continue;
        if (y === null || q.top > y + 14) {
          if (n) chars.push(n);
          n = 0;
          y = q.top;
        }
        n++;
      }
    }
    if (n) chars.push(n);
  }
  if (chars.length) out.longestLine = Math.max(...chars);
  out.rows = [
    ...page.querySelectorAll("table"),
  ]
    .map((t) =>
      [
        ...t.tBodies[0].rows,
      ].map((x) => r(x.getBoundingClientRect().height)),
    )
    .map((a) => ({
      max: Math.max(...a),
      min: Math.min(...a),
      n: a.length,
    }));
  const controls = [
    ...page.querySelectorAll("button,input,select,textarea,.menu a,.top a"),
  ].filter((e) => !e.closest("[data-cover]"));
  out.controls = controls.length;
  const seen = controls.filter((e) => inWin(e) && !e.closest("[data-blank]"));
  out.controlsSeen = seen.length;
  const cover = [
    ...document.querySelectorAll("[data-cover]"),
  ].find((e) => e.matches(":popover-open,:modal"));
  if (cover) {
    const c = cover.getBoundingClientRect();
    const hit = (e) => {
      const q = e.getBoundingClientRect();
      return (
        q.left < c.right &&
        q.right > c.left &&
        q.top < c.bottom &&
        q.bottom > c.top
      );
    };
    out.cover = [
      r(c.left),
      r(c.top),
      r(c.right),
      r(c.bottom),
    ];
    out.blankButNotCovered = controls
      .filter((e) => e.closest("[data-blank]") && inWin(e) && !hit(e))
      .map((e) =>
        (e.ariaLabel || e.parentElement.textContent || e.textContent)
          .trim()
          .slice(0, 30),
      );
    out.blankAndCovered = controls
      .filter((e) => e.closest("[data-blank]") && inWin(e) && hit(e))
      .map((e) =>
        (e.ariaLabel || e.parentElement.textContent || e.textContent)
          .trim()
          .slice(0, 30),
      );
    out.wordsBlankNotCovered = [
      ...page.querySelectorAll("h2,legend,p,label"),
    ]
      .filter(
        (e) =>
          e.closest("[data-blank]") &&
          !e.closest("[data-cover]") &&
          inWin(e) &&
          !hit(e),
      )
      .map((e) => e.textContent.trim().slice(0, 40));
    out.ground = [
      getComputedStyle(cover).backgroundColor,
      getComputedStyle(page).backgroundColor,
      getComputedStyle(document.body).backgroundColor,
      getComputedStyle(cover).borderTopColor,
    ];
  }
  out.units = [
    ...page.querySelectorAll(".unit"),
  ]
    .slice(0, 3)
    .map((u) => {
      const c = u.querySelector(".claim").getBoundingClientRect(),
        q = u.querySelector(".proof").getBoundingClientRect();
      return {
        claim: [
          r(c.left),
          r(c.top),
          r(c.right),
          r(c.bottom),
        ],
        proof: [
          r(q.left),
          r(q.top),
          r(q.right),
          r(q.bottom),
        ],
      };
    });
  out.styles = [
    ...page.querySelectorAll(".opt, button"),
  ].map((e) => {
    const i = e.querySelector("input") ?? e,
      s = getComputedStyle(i);
    return [
      e.textContent.trim().slice(0, 24),
      i.disabled,
      s.borderTopStyle,
      s.borderTopWidth,
      s.borderTopColor,
      getComputedStyle(e).color,
      s.backgroundColor,
    ];
  });
  return JSON.stringify(out, null, 1);
})();
