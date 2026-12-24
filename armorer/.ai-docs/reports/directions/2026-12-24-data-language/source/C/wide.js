// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { bearing, el, print, sorted } from "./figure.js";

const W = 560;
const pen = document.createElement("canvas").getContext("2d");
export const wide = (text, size = 18, weight = 600) => {
  const probe = el("span", {
    style: `position:absolute;visibility:hidden;white-space:nowrap;font:${weight} ${size}px Inter;font-variant-numeric:tabular-nums`,
  });
  probe.textContent = text;
  document.body.append(probe);
  const width = probe.getBoundingClientRect().width;
  probe.remove();
  return width;
};
export const top = (measure) =>
  Math.max(...measure.groups.flatMap((group) => group.runs));
export const put = (plot, text, x, y, style = "", kind = "f") => {
  const node = el("span", {
    class: kind,
    style: `left:${x}px;top:${y}px;${style}`,
  });
  node.textContent = text;
  plot.append(node);
  return node;
};
export const list = (
  plot,
  measure,
  {
    pitch = 18,
    size = 18,
    weight = 600,
    order = sorted,
    decimals = 0,
    part = "left",
    gap = 14,
    name = "above",
    mark = null,
  } = {},
) => {
  const max = top(measure);
  const widest = wide(print(max, decimals), size, weight);
  const scale =
    (part === "right" ? W : part === "centre" ? W - widest / 2 : W - widest) /
    max;
  let y = 0;
  for (const group of measure.groups) {
    if (name === "above") {
      put(plot, group.name, 0, y, "", "n");
      y += 24;
    }
    order(group.runs).forEach((run, i) => {
      const text = print(run, decimals);
      const width = wide(text, size, weight);
      const whole = wide(text.split(".")[0], size, weight);
      const shift = {
        centre: width / 2,
        left: bearing(text) * size,
        point: whole + size * 0.13,
        right: width - size * 0.06,
      }[part];
      const x = run * scale - shift;
      const own = mark?.(i, group.runs.length) ?? "";
      put(
        plot,
        text,
        x,
        y,
        `font-size:${size}px;line-height:${size}px;font-weight:${weight};${own}`,
      );
      if (name === "beside" && i === 0)
        x > wide(group.name, 18, 400) + 12
          ? put(
              plot,
              group.name,
              x - wide(group.name, 18, 400) - 12,
              y + (size - 18) * 0.86,
              "",
              "n",
            )
          : put(plot, group.name, x + width + 12, y, "", "n");
      if (name === "edge" && i === 0)
        put(plot, group.name, 0, y + (size - 18) * 0.86, "", "n");
      y += pitch;
    });
    y += gap;
  }
  plot.style.height = `${y - gap}px`;
};
export const dodge = (
  plot,
  measure,
  { base = "top", gapX = 7, decimals = 0 } = {},
) => {
  const max = top(measure);
  const widest = wide(print(max, decimals));
  const scale = (W - widest) / max;
  let y = 0;
  for (const group of measure.groups) {
    put(plot, group.name, 0, y, "", "n");
    y += 24;
    const rows = [];
    const at = sorted(group.runs).map((run) => {
      const x = run * scale;
      const width = wide(print(run, decimals));
      let row = rows.findIndex((end) => x >= end + gapX);
      if (row < 0) row = rows.push(0) - 1;
      rows[row] = x + width;
      return [
        run,
        x,
        row,
      ];
    });
    for (const [run, x, row] of at) {
      const text = print(run, decimals);
      put(
        plot,
        text,
        x - bearing(text) * 18,
        y + (base === "top" ? row : rows.length - 1 - row) * 18,
      );
    }
    y += rows.length * 18 + 14;
  }
  plot.style.height = `${y - 14}px`;
};
export const sheet = async (
  title,
  versions,
  cases = [
    "1",
    "3",
    "5",
  ],
) => {
  await document.fonts.load("600 18px Inter");
  await document.fonts.load("400 18px Inter");
  await document.fonts.ready;
  const grid = el("div", {
    class: "sheet",
  });
  document.body.append(el("h1", {}, title), grid);
  for (const [number, name, note, draw] of versions) {
    const cell = el(
      "section",
      {
        class: "cell",
      },
      el("h2", {}, `${number}. ${name}`),
      el("p", {}, note),
    );
    grid.append(cell);
    for (const id of cases) {
      const plot = el("div", {
        class: "plot",
      });
      cell.append(plot);
      draw(plot, window.DATA.cases[id], id);
    }
  }
};
