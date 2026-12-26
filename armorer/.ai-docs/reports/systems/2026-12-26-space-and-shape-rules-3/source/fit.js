// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

globalThis.fitTables = (which = ".compare") => {
  const all = (query, from = document) => [
    ...from.querySelectorAll(query),
  ];
  const one = (query, from = document) => from.querySelector(query);
  for (const box of all(which)) {
    const note = box.nextElementSibling;
    const heads = all("thead th", box).slice(1);
    const tell = () => {
      const edge = box.getBoundingClientRect().right;
      const hidden = heads.filter(
        (head) => head.getBoundingClientRect().right > edge + 1,
      ).length;
      box.toggleAttribute("data-cut", hidden > 0);
      box.toggleAttribute("data-moved", box.scrollLeft > 0);
      if (!note) return;
      note.hidden = hidden === 0;
      note.textContent = `${hidden} of ${heads.length} columns are further right.`;
    };
    const fit = () => {
      delete box.dataset.fit;
      for (const head of heads) {
        head.style.minInlineSize = "";
        head.removeAttribute("data-first");
      }
      if (box.scrollWidth > box.clientWidth + 1) {
        const first = one("thead th", box);
        const side = first.checkVisibility()
          ? first.getBoundingClientRect().width
          : 0;
        const room = box.clientWidth - side;
        const views = [
          [],
        ];
        for (const head of heads) {
          const wide = head.getBoundingClientRect().width;
          const now = views.at(-1);
          if (
            now.length > 0 &&
            now.reduce((sum, [, w]) => sum + w, wide) > room
          )
            views.push([
              [
                head,
                wide,
              ],
            ]);
          else
            now.push([
              head,
              wide,
            ]);
        }
        for (const view of views) {
          const more =
            Math.max(0, room - view.reduce((sum, [, w]) => sum + w, 0)) /
            view.length;
          for (const [at, [head, wide]] of view.entries()) {
            head.style.minInlineSize = `${wide + more}px`;
            head.toggleAttribute("data-first", at === 0);
          }
        }
        box.style.setProperty("--side", `${side}px`);
        box.dataset.fit = "yes";
      }
      tell();
    };
    box.addEventListener("scroll", tell);
    new ResizeObserver(fit).observe(box);
    fit();
  }
};
