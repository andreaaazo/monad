// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
() => {
  const out = {};
  for (const host of document.querySelectorAll("[data-case]")) {
    const icon = host.querySelector(".icon");
    const svg = icon.querySelector("svg");
    const after = icon.classList.contains("icon-after");
    const walk = document.createTreeWalker(host, NodeFilter.SHOW_TEXT);
    const nodes = [];
    while (walk.nextNode())
      if (
        walk.currentNode.data.trim() &&
        icon.compareDocumentPosition(walk.currentNode) & (after ? 2 : 4)
      )
        nodes.push(walk.currentNode);
    const text = after ? nodes.pop() : nodes[0];
    const at = after ? text.data.trimEnd().length - 1 : 0;
    const range = document.createRange();
    range.setStart(text, at);
    range.setEnd(text, at + 1);
    const torn = [];
    for (let w = 60; w <= 460; w++) {
      host.style.width = `${w}px`;
      const a = svg.getBoundingClientRect();
      const b = range.getBoundingClientRect();
      if (Math.abs(a.top + a.bottom - b.top - b.bottom) > 12) torn.push(w);
    }
    host.style.width = "288px";
    out[host.dataset.case] = {
      from: torn[0] ?? null,
      to: torn.at(-1) ?? null,
      torn: torn.length,
      widths: 401,
    };
  }
  return out;
};
