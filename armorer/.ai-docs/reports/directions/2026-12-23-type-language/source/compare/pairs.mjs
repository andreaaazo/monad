// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const rgb = (c) => c.match(/[\d.]+/g).map(Number);
  const hex = (c) =>
    c.startsWith("#")
      ? c.toUpperCase()
      : "#" +
        rgb(c)
          .slice(0, 3)
          .map((v) => Math.round(v).toString(16).padStart(2, "0"))
          .join("")
          .toUpperCase();
  const ground = (e) => {
    for (let n = e; n; n = n.parentElement) {
      if (n.dataset?.ground) return n.dataset.ground;
      const c = rgb(getComputedStyle(n).backgroundColor);
      if (c.length < 4 || c[3] === 1)
        return getComputedStyle(n).backgroundColor;
    }
    return "#ffffff";
  };
  const m = {};
  const w = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (w.nextNode()) {
    const e = w.currentNode.parentElement;
    if (!w.currentNode.textContent.trim() || /SCRIPT|STYLE/.test(e.tagName))
      continue;
    const c = getComputedStyle(e);
    const k = hex(c.color) + " " + hex(ground(e));
    const s = Math.round(parseFloat(c.fontSize) * 10) / 10;
    m[k] ??= {};
    const f =
      c.fontFamily.split(",")[0].replace(/["']/g, "") + " " + c.fontWeight;
    m[k][s + "/" + c.fontWeight] = f;
  }
  return JSON.stringify(m);
})();
