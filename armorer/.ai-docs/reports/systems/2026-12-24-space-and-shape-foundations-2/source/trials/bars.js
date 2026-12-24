// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  const bars = [];
  while (walk.nextNode()) {
    const node = walk.currentNode;
    if (
      !node.data.trim() ||
      !node.parentElement.checkVisibility({
        opacityProperty: true,
      })
    )
      continue;
    const range = document.createRange();
    range.selectNodeContents(node);
    const size = Number.parseFloat(
      getComputedStyle(node.parentElement).fontSize,
    );
    for (const r of range.getClientRects()) {
      if (r.width < 2) continue;
      const mid = r.top + r.height / 2;
      bars.push([
        r.left + scrollX,
        mid - size * 0.36 + scrollY,
        r.width,
        size * 0.72,
      ]);
    }
  }
  const style = document.createElement("style");
  style.textContent =
    "body *:not(.bar) { color: transparent !important; text-decoration: none !important; caret-color: transparent !important; } .node { background: #8a8a8a !important; border-color: #8a8a8a !important; } .bar { position: absolute; background: #8a8a8a; }";
  document.head.append(style);
  for (const [x, y, w, h] of bars) {
    const bar = document.createElement("div");
    bar.className = "bar";
    bar.style.cssText = `left:${x}px;top:${y}px;width:${w}px;height:${h}px`;
    document.body.append(bar);
  }
})();
