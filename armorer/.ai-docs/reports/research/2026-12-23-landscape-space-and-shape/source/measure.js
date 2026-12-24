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
  const key = (p) => {
    const s = getComputedStyle(p);
    return s.fontFamily.split(",")[0] + "|" + s.fontSize + "|" + s.lineHeight;
  };
  const tally = {};
  for (const p of ps) {
    const k = key(p);
    tally[k] = (tally[k] || 0) + p.innerText.length;
  }
  const top = Object.entries(tally).sort((a, b) => b[1] - a[1])[0];
  if (!top)
    return {
      error: "no text",
    };
  const body = ps.find((p) => key(p) === top[0]);
  const cs = getComputedStyle(body);
  const probe = body.cloneNode(false);
  probe.removeAttribute("id");
  probe.textContent = "Hx";
  probe.style.cssText =
    "position:absolute;visibility:hidden;margin:0;padding:0;border:0;min-height:0;width:200px";
  body.parentElement.appendChild(probe);
  const line = probe.getBoundingClientRect().height;
  probe.remove();
  const parents = new Set(
    ps.filter((p) => key(p) === top[0]).map((p) => p.parentElement),
  );
  const gaps = [];
  const kinds = {};
  for (const par of parents) {
    const kids = [
      ...par.children,
    ].filter(
      (e) =>
        vis(e) &&
        ![
          "STYLE",
          "SCRIPT",
          "BR",
          "SPAN",
          "A",
          "EM",
          "STRONG",
          "CODE",
          "I",
          "B",
          "SUP",
        ].includes(e.tagName) &&
        getComputedStyle(e).position !== "absolute" &&
        getComputedStyle(e).float === "none",
    );
    for (let i = 1; i < kids.length; i++) {
      const a = kids[i - 1].getBoundingClientRect(),
        b = kids[i].getBoundingClientRect();
      const g = b.top - a.bottom;
      const ov = Math.min(a.right, b.right) - Math.max(a.left, b.left);
      if (ov > 0 && g >= 1 && g < 240) {
        const v = Math.round(g * 100) / 100;
        gaps.push(v);
        const k = /^H[1-6]$/.test(kids[i].tagName)
          ? ">H"
          : /^H[1-6]$/.test(kids[i - 1].tagName)
            ? "H>"
            : kids[i - 1].tagName === "P" && kids[i].tagName === "P"
              ? "PP"
              : "other";
        (kinds[k] = kinds[k] || []).push(v);
      }
    }
  }
  const all = [
    ...document.querySelectorAll("body *"),
  ].filter((e) => vis(e) && !e.closest("svg"));
  let ring = 0,
    boxes = 0,
    rad = 0,
    shadow = 0,
    border = 0,
    rule = 0;
  const rv = {},
    bw = {};
  for (const e of all) {
    const s = getComputedStyle(e);
    const bg = s.backgroundColor;
    const hasBg = bg !== "rgba(0, 0, 0, 0)" && bg !== "transparent";
    const w = [
      "Top",
      "Right",
      "Bottom",
      "Left",
    ].map((k) =>
      s["border" + k + "Style"] === "none" ||
      /, 0\)$/.test(s["border" + k + "Color"])
        ? 0
        : parseFloat(s["border" + k + "Width"]),
    );
    const full = w.every((x) => x > 0),
      any = w.some((x) => x > 0);
    const sh =
      s.boxShadow !== "none" &&
      !/^rgba\(0, 0, 0, 0\) 0px 0px 0px 0px(, rgba\(0, 0, 0, 0\) 0px 0px 0px 0px)*$/.test(
        s.boxShadow,
      );
    const r = parseFloat(s.borderTopLeftRadius) || 0;
    if (any && !full) rule++;
    if (
      full ||
      sh ||
      (hasBg && r > 0) ||
      (hasBg &&
        e.parentElement &&
        getComputedStyle(e.parentElement).backgroundColor !== bg &&
        e.getBoundingClientRect().height > 12)
    ) {
      boxes++;
      if (r > 0) {
        rad++;
        const q =
          /%/.test(s.borderTopLeftRadius) ||
          r * 2 >= e.getBoundingClientRect().height - 1
            ? "full"
            : String(Math.round(r * 10) / 10);
        rv[q] = (rv[q] || 0) + 1;
      }
      if (sh) {
        const parts = s.boxShadow
          .split(/,(?![^(]*\))/)
          .filter((p) => !/, 0\)|\/ 0\)/.test(p));
        const blur = parts.some(
          (p) =>
            parseFloat(
              (p
                .replace(/rgba?\([^)]*\)|[a-z]+\([^)]*\)|#\w+/g, "")
                .match(/-?[\d.]+px/g) || [])[2],
            ) > 0,
        );
        if (blur) shadow++;
        else ring++;
      }
      if (full) {
        border++;
      }
    }
    if (any) {
      const m = String(Math.max(...w));
      bw[m] = (bw[m] || 0) + 1;
    }
  }
  return {
    border,
    boxes,
    bw,
    cssLine: cs.lineHeight,
    font: top[0].split("|")[0],
    gaps,
    kinds,
    line: Math.round(line * 100) / 100,
    n: gaps.length,
    rad,
    ring,
    rule,
    rv,
    shadow,
    size: parseFloat(cs.fontSize),
    width: Math.round(body.getBoundingClientRect().width),
  };
})();
