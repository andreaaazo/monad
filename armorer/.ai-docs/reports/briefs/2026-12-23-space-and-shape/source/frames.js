// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(async () => {
  for (let y = 0; y < Math.min(document.body.scrollHeight, 16000); y += 1500) {
    scrollTo(0, y);
    await new Promise((r) => setTimeout(r, 60));
  }
  scrollTo(0, 0);
  await new Promise((r) => setTimeout(r, 200));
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
  const chrome = (e) =>
    e.closest(
      "nav,header,footer,aside,[role=navigation],[role=banner],[role=contentinfo],[role=dialog],dialog",
    );
  const ink = (e) => {
    const g = document.createRange();
    g.selectNodeContents(e);
    const r = [
      ...g.getClientRects(),
    ].filter((x) => x.width > 1 && x.height > 1);
    return r.length
      ? {
          bottom: Math.max(...r.map((x) => x.bottom)),
          top: Math.min(...r.map((x) => x.top)),
        }
      : null;
  };
  const caps = [];
  for (const f of document.querySelectorAll("figure")) {
    const c = f.querySelector("figcaption");
    if (!c || !vis(c) || !vis(f) || c.innerText.trim().length < 15) continue;
    const m = [
      ...f.querySelectorAll("img,svg,canvas,video,table,pre,iframe"),
    ].filter(
      (x) => vis(x) && !c.contains(x) && x.getBoundingClientRect().height > 60,
    );
    if (!m.length) continue;
    const cb = ink(c);
    if (!cb) continue;
    const mb = Math.max(...m.map((x) => x.getBoundingClientRect().bottom)),
      mt = Math.min(...m.map((x) => x.getBoundingClientRect().top));
    const below = cb.top >= mb - 2,
      above = cb.bottom <= mt + 2;
    if (!below && !above) {
      caps.push({
        side: true,
      });
      continue;
    }
    const near = below ? cb.top - mb : mt - cb.bottom;
    const texts = [
      ...document.querySelectorAll("p,h1,h2,h3,h4,li,pre,table,figure"),
    ]
      .filter((x) => vis(x) && !f.contains(x) && !x.contains(f))
      .map((x) => ink(x) || x.getBoundingClientRect());
    const far = below
      ? Math.min(
          ...texts
            .filter((t) => t.top >= cb.bottom - 1)
            .map((t) => t.top - cb.bottom),
        )
      : Math.min(
          ...texts
            .filter((t) => t.bottom <= cb.top + 1)
            .map((t) => cb.top - t.bottom),
        );
    if (isFinite(far))
      caps.push({
        far: Math.round(far * 10) / 10,
        near: Math.round(near * 10) / 10,
      });
  }
  const solid = (c) => !/rgba\(.*, 0\)|transparent/.test(c);
  const back = (q) => {
    while (q) {
      const b = getComputedStyle(q).backgroundColor;
      if (solid(b)) return b;
      q = q.parentElement;
    }
    return "rgb(255, 255, 255)";
  };
  let frames = 0,
    held = 0;
  const depth = {};
  for (const e of document.querySelectorAll(
    "div,section,article,li,figure,blockquote,details,fieldset,a",
  )) {
    if (!vis(e) || chrome(e) || e.closest("table,pre,svg")) continue;
    const r = e.getBoundingClientRect();
    if (r.width < 120 || r.height < 60 || r.width > innerWidth * 0.98) continue;
    const words = e.innerText.trim().length;
    if (words < 40) continue;
    if (
      [
        ...e.querySelectorAll("pre"),
      ].reduce((n, x) => n + x.innerText.trim().length, 0) >
      words * 0.8
    )
      continue;
    const drawn = [
      "::before",
      "::after",
    ].some((q) => {
      const z = getComputedStyle(e, q);
      return (
        z.content !== "none" &&
        z.position === "absolute" &&
        parseFloat(z.width) > r.width * 0.9 &&
        parseFloat(z.height) > r.height * 0.9 &&
        ([
          "Top",
          "Right",
          "Bottom",
          "Left",
        ].every(
          (k) =>
            parseFloat(z[`border${k}Width`]) > 0 &&
            z[`border${k}Style`] !== "none",
        ) ||
          z.boxShadow !== "none")
      );
    });
    const s = getComputedStyle(e);
    const own =
      solid(s.backgroundColor) && back(e.parentElement) !== s.backgroundColor;
    const bd = [
      "Top",
      "Right",
      "Bottom",
      "Left",
    ].every(
      (k) =>
        parseFloat(s[`border${k}Width`]) > 0 &&
        s[`border${k}Style`] !== "none" &&
        solid(s[`border${k}Color`]),
    );
    if (
      drawn ||
      own ||
      bd ||
      (s.boxShadow !== "none" && !/rgba\([^)]*, 0\)/.test(s.boxShadow))
    )
      frames++;
  }
  const main =
    document.querySelector("main,article,[role=main]") || document.body;
  const xs = {};
  for (const e of main.querySelectorAll(
    "p,h1,h2,h3,h4,h5,li,td,th,dt,dd,figcaption,pre,figure,table",
  )) {
    if (!vis(e) || chrome(e)) continue;
    const r = e.getBoundingClientRect();
    if (r.top > innerHeight || r.bottom < 0) continue;
    const i = ink(e);
    if (!i) continue;
    const g = document.createRange();
    g.selectNodeContents(e);
    const l = Math.round(
      Math.min(
        ...[
          ...g.getClientRects(),
        ]
          .filter((x) => x.width > 1)
          .map((x) => x.left),
      ),
    );
    xs[l] = (xs[l] || 0) + 1;
  }
  const k = Object.keys(xs)
    .map(Number)
    .sort((a, b) => a - b);
  let edges = 0,
    last = -99;
  for (const x of k) {
    if (x - last > 3) edges++;
    last = x;
  }
  return {
    caps,
    edges,
    frames,
    height: document.body.scrollHeight,
  };
})();
