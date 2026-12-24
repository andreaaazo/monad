// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

(() => {
  const seen = new Map();
  const clear = "rgba(0, 0, 0, 0)";
  const ground = (el) => {
    for (let e = el; e; e = e.parentElement)
      if (getComputedStyle(e).backgroundColor !== clear) return e;
    return document.documentElement;
  };
  for (const el of document.querySelectorAll("*")) {
    const color = getComputedStyle(el).backgroundColor;
    if (color === clear || seen.has(color)) continue;
    const r = el.getBoundingClientRect();
    if (r.width < 6 || r.height < 6) continue;
    for (const [dx, dy] of [
      [
        r.width / 2,
        r.height / 2,
      ],
      [
        5,
        window.shotAt - scrollY - r.top + 5,
      ],
      [
        5,
        5,
      ],
      [
        r.width - 5,
        5,
      ],
      [
        5,
        r.height - 5,
      ],
    ]) {
      const x = r.left + dx,
        y = r.top + dy + scrollY;
      if (y < window.shotAt || y > window.shotAt + window.shotTall - 3)
        continue;
      scrollTo(0, Math.max(0, y - innerHeight / 2));
      const top = document.elementFromPoint(x, y - scrollY);
      const words = document.caretPositionFromPoint?.(x, y - scrollY);
      const box = document.createRange();
      let text = false;
      if (words?.offsetNode?.nodeType === 3) {
        box.selectNodeContents(words.offsetNode);
        text = [
          ...box.getClientRects(),
        ].some(
          (b) =>
            x >= b.left - 2 &&
            x <= b.right + 2 &&
            y - scrollY >= b.top &&
            y - scrollY <= b.bottom,
        );
      }
      if (top && ground(top) === el && !text) {
        seen.set(color, {
          color,
          x,
          y: y - window.shotAt,
        });
        break;
      }
    }
    scrollTo(0, 0);
  }
  return JSON.stringify({
    points: [
      ...seen.values(),
    ],
    wide: innerWidth,
  });
})();
