// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const vis = (e) => {
    const r = e.getBoundingClientRect(),
      s = getComputedStyle(e);
    return (
      r.width > 1 &&
      r.height > 1 &&
      s.visibility !== "hidden" &&
      s.display !== "none" &&
      +s.opacity > 0.05
    );
  };
  const ps = [
    ...document.querySelectorAll("p"),
  ].filter((p) => vis(p) && p.innerText.trim().length > 60);
  if (!ps.length) return null;
  const col = {};
  for (const p of ps) {
    const r = p.getBoundingClientRect();
    const k = Math.round(r.left);
    col[k] = (col[k] || 0) + p.innerText.length;
  }
  const left = +Object.entries(col).sort((a, b) => b[1] - a[1])[0][0];
  const body = ps.filter(
    (p) => Math.abs(p.getBoundingClientRect().left - left) < 3,
  );
  const sizes = {};
  for (const p of body) {
    const s = getComputedStyle(p);
    const k = s.fontSize;
    sizes[k] = (sizes[k] || 0) + p.innerText.length;
  }
  const size = parseFloat(
    Object.entries(sizes).sort((a, b) => b[1] - a[1])[0][0],
  );
  const probe = body.find(
    (p) => parseFloat(getComputedStyle(p).fontSize) === size,
  );
  const c = probe.cloneNode(false);
  c.textContent = "x";
  probe.parentNode.insertBefore(c, probe);
  const h1 = c.getBoundingClientRect().height;
  c.innerHTML = "x<br>x";
  const line = Math.round((c.getBoundingClientRect().height - h1) * 100) / 100;
  c.remove();
  const box = (e) => {
    const g = document.createRange();
    g.selectNodeContents(e);
    const r = [
      ...g.getClientRects(),
    ].filter((x) => x.width > 1 && x.height > 1);
    if (!r.length) return null;
    return {
      bottom: Math.max(...r.map((x) => x.bottom)),
      left: Math.min(...r.map((x) => x.left)),
      top: Math.min(...r.map((x) => x.top)),
    };
  };
  const outer = (e) => {
    const r = e.getBoundingClientRect();
    return {
      bottom: r.bottom,
      top: r.top,
    };
  };
  const blocks = [
    ...document.querySelectorAll(
      "h1,h2,h3,h4,p,ul,ol,figure,table,pre,blockquote,dl",
    ),
  ]
    .filter(
      (e) =>
        vis(e) &&
        !e.parentElement.closest(
          "ul,ol,figure,table,pre,blockquote,dl,nav,footer,aside",
        ),
    )
    .filter((e) => {
      const r = e.getBoundingClientRect();
      return r.left < left + 40 && r.right > left + 40;
    })
    .map((e) => ({
      t: e.tagName,
      ...outer(e),
    }))
    .sort((a, b) => a.top - b.top);
  const above = [],
    below = [],
    para = [],
    all = [];
  for (let i = 1; i < blocks.length; i++) {
    const a = blocks[i - 1],
      b = blocks[i];
    const g = Math.round((b.top - a.bottom) * 10) / 10;
    if (g < 0 || g > 260) continue;
    all.push(g);
    if (/H[234]/.test(b.t) && !/H/.test(a.t))
      above.push([
        b.t,
        g,
      ]);
    if (/H[234]/.test(a.t) && !/H/.test(b.t))
      below.push([
        a.t,
        g,
      ]);
    if (a.t === "P" && b.t === "P") para.push(g);
  }
  const edges = {};
  const H = innerHeight;
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  let n;
  while ((n = walk.nextNode())) {
    if (!n.data.trim() || !vis(n.parentElement)) continue;
    const g = document.createRange();
    g.selectNodeContents(n);
    const r = g.getClientRects()[0];
    if (!r || r.top > H || r.bottom < 0 || r.left < 0 || r.left > innerWidth)
      continue;
    const k = Math.round(r.left);
    edges[k] = (edges[k] || 0) + 1;
  }
  const xs = Object.keys(edges)
    .map(Number)
    .sort((a, b) => a - b);
  let cl = 0,
    last = -99;
  for (const x of xs) {
    if (x - last > 2) cl++;
    last = x;
  }
  let boxes = 0;
  for (const e of document.querySelectorAll("body *")) {
    if (!vis(e)) continue;
    const r = e.getBoundingClientRect();
    if (
      r.width < 24 ||
      r.height < 16 ||
      r.top > H ||
      r.bottom < 0 ||
      r.width > innerWidth * 0.98
    )
      continue;
    const s = getComputedStyle(e);
    const p = e.parentElement;
    const bg = s.backgroundColor;
    const own =
      !/rgba\(.*, 0\)|transparent/.test(bg) &&
      (() => {
        let q = p;
        while (q) {
          const b = getComputedStyle(q).backgroundColor;
          if (!/rgba\(.*, 0\)|transparent/.test(b)) return b !== bg;
          q = q.parentElement;
        }
        return bg !== "rgb(255, 255, 255)";
      })();
    const bd = [
      "Top",
      "Right",
      "Bottom",
      "Left",
    ].every(
      (k) =>
        parseFloat(s[`border${k}Width`]) > 0 &&
        s[`border${k}Style`] !== "none" &&
        !/rgba\(.*, 0\)|transparent/.test(s[`border${k}Color`]),
    );
    if (own || bd || s.boxShadow !== "none") boxes++;
  }
  return {
    above,
    all,
    below,
    boxes,
    edges: cl,
    line,
    para,
    size,
  };
})();
