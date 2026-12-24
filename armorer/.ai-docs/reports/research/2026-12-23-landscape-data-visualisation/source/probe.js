// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
// The sizes, weights and colours of the text and the lines under a selector.
(sel, nth) => {
  const root =
    [
      ...document.querySelectorAll(sel),
    ][nth] || document.body;
  const vis = (e) => {
    const r = e.getBoundingClientRect();
    const s = getComputedStyle(e);
    return (
      r.width + r.height > 0 &&
      s.visibility !== "hidden" &&
      s.display !== "none" &&
      +s.opacity > 0.02
    );
  };
  const scaleOf = (e) => {
    const s = e.ownerSVGElement;
    if (!s) return 1;
    const m = e.getScreenCTM && e.getScreenCTM();
    return m ? Math.hypot(m.a, m.b) : 1;
  };
  const texts = new Map(),
    lines = new Map();
  const add = (m, k, v) => {
    const o = m.get(k) || {
      ex: [],
      n: 0,
    };
    o.n++;
    if (o.ex.length < 4 && v) o.ex.push(v);
    m.set(k, o);
  };
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  let n;
  while ((n = walker.nextNode())) {
    const t = n.nodeValue.trim();
    const p = n.parentElement;
    if (!t || !p || !vis(p) || /SCRIPT|STYLE/.test(p.tagName)) continue;
    const s = getComputedStyle(p);
    const k = [
      (parseFloat(s.fontSize) * scaleOf(p)).toFixed(1),
      s.fontWeight,
      p.ownerSVGElement ? s.fill : s.color,
      s.fontFamily.split(",")[0].replace(/"/g, ""),
      s.fontVariantNumeric,
      p.ownerSVGElement ? "svg" : "html",
      s.textTransform === "none" ? "" : s.textTransform,
    ].join("|");
    add(texts, k, t.slice(0, 46));
  }
  for (const e of root.querySelectorAll("line,path,polyline,rect,circle")) {
    if (!vis(e)) continue;
    const s = getComputedStyle(e);
    const sc = scaleOf(e);
    const r = e.getBoundingClientRect();
    if (s.stroke !== "none") {
      const dir =
        r.height < 1.5 * parseFloat(s.strokeWidth) + 1
          ? "h"
          : r.width < 1.5 * parseFloat(s.strokeWidth) + 1
            ? "v"
            : "x";
      add(
        lines,
        [
          "stroke",
          e.tagName,
          dir,
          (
            parseFloat(s.strokeWidth) *
            (s.vectorEffect === "non-scaling-stroke" ? 1 : sc)
          ).toFixed(2),
          s.stroke,
          "op" + (+s.strokeOpacity * +s.opacity).toFixed(2),
          s.strokeDasharray === "none" ? "" : "dash " + s.strokeDasharray,
        ].join("|"),
        Math.round(r.width) + "x" + Math.round(r.height),
      );
    } else if (
      e.tagName === "rect" ||
      (e.tagName === "path" && s.fill !== "none")
    )
      add(
        lines,
        [
          "fill",
          e.tagName,
          s.fill,
          "op" + (+s.fillOpacity * +s.opacity).toFixed(2),
        ].join("|"),
        Math.round(r.width) + "x" + Math.round(r.height),
      );
  }
  const srt = (m) =>
    [
      ...m,
    ]
      .sort((a, b) => b[1].n - a[1].n)
      .slice(0, 26)
      .map(([k, v]) => v.n + "x " + k + "  e.g. " + v.ex.join(" / "));
  let bg = "",
    e = root;
  while (e) {
    const c = getComputedStyle(e).backgroundColor;
    if (c && !/, 0\)|transparent/.test(c)) {
      bg = c;
      break;
    }
    e = e.parentElement;
  }
  const r = root.getBoundingClientRect();
  return JSON.stringify(
    {
      bg,
      box: Math.round(r.width) + "x" + Math.round(r.height),
      marks: srt(lines),
      texts: srt(texts),
    },
    null,
    1,
  );
};
