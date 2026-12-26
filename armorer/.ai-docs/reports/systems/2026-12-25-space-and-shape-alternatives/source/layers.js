// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const LAYERS = [
    "grid",
    "space",
    "corners",
    "edges",
    "elevation",
    "roles",
  ];
  const SOLUTIONS = {
    elevation: [
      "a",
      "b",
      "c",
      "d",
    ],
  };
  const WHOLE = [
    "a",
    "b",
    "c",
  ];
  const root = document.documentElement;
  const here = new URL(".", document.currentScript.src);
  const sheets = new Map();
  const place = (layer, solution) => {
    if (!(SOLUTIONS[layer] ?? WHOLE).includes(solution)) {
      throw new Error(`No solution "${solution}" for the layer "${layer}"`);
    }
    if (root.dataset[layer] === solution) return;
    const link = document.createElement("link");
    link.rel = "stylesheet";
    link.blocking = "render";
    link.href = new URL(`solutions/${solution}/${layer}.css`, here).href;
    const before = sheets.get(layer);
    link.addEventListener("load", () => before?.remove());
    if (before) before.after(link);
    else document.head.append(link);
    sheets.set(layer, link);
    root.dataset[layer] = solution;
  };
  const apply = (choice) => {
    for (const layer of LAYERS) {
      const solution = choice[layer] ?? choice.all;
      if (solution) place(layer, solution);
    }
    if (choice.theme) root.dataset.theme = choice.theme;
    if (choice.motion) root.dataset.motion = choice.motion;
  };
  const common = document.createElement("link");
  common.rel = "stylesheet";
  common.blocking = "render";
  common.href = new URL("solutions/common.css", here).href;
  document.head.append(common);
  const covers = document.createElement("script");
  covers.src = new URL("covers.js", here).href;
  document.head.append(covers);
  apply({
    all: "a",
    ...Object.fromEntries(new URLSearchParams(location.search)),
  });
  addEventListener("DOMContentLoaded", () => {
    for (const table of document.querySelectorAll("table")) {
      const names = [
        ...table.querySelectorAll("thead tr:last-child > *"),
      ].map((cell) => cell.textContent.trim());
      table.style.setProperty("--n", names.length - 1);
      for (const row of table.querySelectorAll("tbody tr")) {
        [
          ...row.children,
        ].forEach((cell, column) => {
          cell.dataset.of = names[column] ?? "";
        });
      }
    }
  });
  const MARKS =
    ".top, .opening > *, main > *, .part, .part-body > *, .group, .tile, tr, .field, .entry, .foot";
  const marks = () =>
    [
      ...document.querySelectorAll(MARKS),
    ].filter(
      (mark) => mark.checkVisibility() && mark.getClientRects().length > 0,
    );
  let quiet = 0;
  const say = () => {
    if (parent === window || performance.now() < quiet) return;
    const list = [
      ...document.querySelectorAll(MARKS),
    ];
    const above = marks().findLast(
      (mark) => mark.getBoundingClientRect().top <= 1,
    );
    const box = above?.getBoundingClientRect();
    parent.postMessage(
      {
        index: above ? list.indexOf(above) : -1,
        kind: "at",
        part: box ? Math.min(1, -box.top / Math.max(box.height, 1)) : 0,
      },
      "*",
    );
  };
  addEventListener("scroll", () => requestAnimationFrame(say), {
    passive: true,
  });
  addEventListener("keydown", (event) => {
    const typed = event.target.matches?.("input, select, textarea");
    if (
      parent === window ||
      typed ||
      event.ctrlKey ||
      event.metaKey ||
      event.altKey
    )
      return;
    parent.postMessage(
      {
        key: event.key,
        kind: "key",
      },
      "*",
    );
  });
  addEventListener("message", ({ data }) => {
    if (data?.kind === "layers") apply(data.choice);
    if (data?.kind === "go") {
      quiet = performance.now() + 200;
      const mark = document.querySelectorAll(MARKS)[data.index];
      const box = mark?.getBoundingClientRect();
      scrollTo({
        behavior: "instant",
        top: box ? scrollY + box.top + box.height * data.part : 0,
      });
    }
  });
})();
