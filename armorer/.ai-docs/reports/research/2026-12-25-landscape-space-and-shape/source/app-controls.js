// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const V = [
    ...document.querySelectorAll("body *"),
  ].filter((e) => {
    const r = e.getBoundingClientRect();
    if (
      r.width < 2 ||
      r.height < 2 ||
      r.bottom < 0 ||
      r.top > innerHeight ||
      r.right < 0 ||
      r.left > innerWidth
    )
      return false;
    const c = getComputedStyle(e);
    return (
      c.visibility !== "hidden" &&
      c.display !== "none" &&
      !e.closest("svg,canvas,pre,code")
    );
  });
  const h = {};
  let n = 0;
  const add = (v) => {
    const x = Math.round(parseFloat(v) * 10) / 10;
    if (x > 0 && x < 200) {
      h[x] = (h[x] || 0) + 1;
      n++;
    }
  };
  for (const e of V) {
    const c = getComputedStyle(e);
    add(c.paddingTop);
    add(c.paddingBottom);
    add(c.paddingLeft);
    add(c.paddingRight);
    if (/flex|grid/.test(c.display) && e.children.length > 1) {
      add(c.rowGap);
      add(c.columnGap);
    }
  }
  const ctl = V.filter((e) =>
    e.matches(
      'button,a[href],input,select,textarea,[role=button],[role=tab],[role=menuitem],[role=option],[role=checkbox],[role=treeitem],[role=combobox],[tabindex="0"]',
    ),
  );
  const box = ctl
    .map((e) => {
      const r = e.getBoundingClientRect(),
        c = getComputedStyle(e);
      const inl = c.display === "inline";
      return {
        bd:
          parseFloat(c.borderTopWidth) > 0 &&
          !/rgba\(.*, 0\)$|transparent/.test(c.borderTopColor) &&
          c.borderTopStyle !== "none",
        bg: !/rgba\(0, 0, 0, 0\)|transparent/.test(c.backgroundColor),
        h: Math.round(r.height),
        inl,
        r: parseFloat(c.borderTopLeftRadius) || 0,
        sh: c.boxShadow !== "none",
        w: Math.round(r.width),
      };
    })
    .filter((b) => !b.inl);
  const u = (x) =>
    n
      ? Math.round(
          (1000 *
            Object.entries(h)
              .filter(([k]) => +k < x)
              .reduce((a, [, v]) => a + v, 0)) /
            n,
        ) / 10
      : 0;
  const top = Object.entries(h)
    .sort((a, b) => b[1] - a[1])
    .slice(0, 10)
    .map(([k, v]) => k + ":" + v)
    .join(" ");
  const hs = box.map((b) => b.h).sort((a, b) => a - b);
  const q = (p) => hs[Math.floor(p * (hs.length - 1))];
  return {
    bordered: Math.round((100 * box.filter((b) => b.bd).length) / box.length),
    controls: box.length,
    filled: Math.round((100 * box.filter((b) => b.bg).length) / box.length),
    h25: q(0.25),
    h50: q(0.5),
    h75: q(0.75),
    n,
    quiet: Math.round(
      (100 * box.filter((b) => !b.bd && !b.bg && !b.sh).length) / box.length,
    ),
    square: Math.round(
      (100 * box.filter((b) => b.r === 0).length) / box.length,
    ),
    title: document.title.slice(0, 70),
    top,
    under8: u(8),
    under14: u(14),
    under24: Math.round(
      (100 * box.filter((b) => b.h < 24 || b.w < 24).length) / box.length,
    ),
    under44: Math.round(
      (100 * box.filter((b) => b.h < 44 || b.w < 44).length) / box.length,
    ),
  };
})();
