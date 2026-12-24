// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
// The lines, ticks and text sizes of every large SVG of a page.
(() => {
  const out = [];
  const vis = (e) => {
    const s = getComputedStyle(e);
    return s.display != "none" && s.visibility != "hidden" && +s.opacity > 0.02;
  };
  const svgs = [
    ...document.querySelectorAll("svg"),
  ]
    .filter((s) => {
      const r = s.getBoundingClientRect();
      return r.width > 250 && r.height > 110 && vis(s);
    })
    .slice(0, 14);
  for (const s of svgs) {
    const R = s.getBoundingClientRect();
    let h = [],
      v = [],
      tk = 0;
    for (const l of s.querySelectorAll("line,path,rect")) {
      const st = getComputedStyle(l);
      if (
        !st.stroke ||
        st.stroke == "none" ||
        !vis(l) ||
        parseFloat(st.strokeWidth) == 0 ||
        (st.stroke.includes(", 0)") && st.stroke.startsWith("rgba"))
      )
        continue;
      const r = l.getBoundingClientRect();
      const d = l.getAttribute("d") || "";
      if (l.tagName == "path" && (d.match(/[LlCcHhVv]/g) || []).length > 2)
        continue;
      if (l.tagName == "rect") continue;
      const k =
        st.strokeWidth +
        " " +
        st.stroke +
        (st.strokeDasharray != "none" ? " dash " + st.strokeDasharray : "") +
        (st.opacity != "1" ? " op" + st.opacity : "");
      if (r.height < 1.5 && r.width > R.width * 0.5) h.push(k);
      else if (r.width < 1.5 && r.height > R.height * 0.4) v.push(k);
      else if (
        (r.width < 12 && r.height < 1.5) ||
        (r.height < 12 && r.width < 1.5)
      )
        tk++;
    }
    const c = (a) => {
      const m = {};
      a.forEach((x) => (m[x] = (m[x] || 0) + 1));
      return Object.entries(m).map(([k, n]) => n + "x " + k);
    };
    const fs = {};
    const box =
      s.closest(
        "figure,section,article>div,.graphic,[class*=chart],[class*=Chart],[class*=graphic]",
      ) || s.parentElement;
    for (const t of [
      ...s.querySelectorAll("text"),
    ]) {
      if (!t.textContent.trim() || !vis(t)) continue;
      const st = getComputedStyle(t);
      const sc =
        s.viewBox && s.viewBox.baseVal && s.viewBox.baseVal.width
          ? R.width / s.viewBox.baseVal.width
          : 1;
      const k =
        (parseFloat(st.fontSize) * sc).toFixed(1) +
        "/" +
        st.fontWeight +
        " " +
        st.fill;
      (fs[k] = fs[k] || []).push(t.textContent.trim().slice(0, 18));
    }
    const near = [];
    const P = box.getBoundingClientRect();
    if (P.height < 1800) {
      for (const e of box.querySelectorAll(
        "h1,h2,h3,h4,h5,p,figcaption,div,span",
      )) {
        if (
          [
            ...e.childNodes,
          ].some((n) => n.nodeType == 3 && n.textContent.trim().length > 3) &&
          !s.contains(e) &&
          vis(e)
        ) {
          const st = getComputedStyle(e);
          near.push(
            parseFloat(st.fontSize) +
              "/" +
              st.fontWeight +
              " " +
              st.color +
              " “" +
              e.textContent.trim().slice(0, 90) +
              "”",
          );
        }
      }
    }
    out.push({
      at:
        Math.round(R.width) +
        "x" +
        Math.round(R.height) +
        "@" +
        Math.round(R.y + scrollY),
      H: c(h),
      near: near.slice(0, 12),
      ticks: tk,
      txt: Object.entries(fs)
        .map(
          ([k, a]) => a.length + "x " + k + " e.g. " + a.slice(0, 3).join("·"),
        )
        .slice(0, 6),
      V: c(v),
    });
  }
  return JSON.stringify(out, null, 1);
})();
