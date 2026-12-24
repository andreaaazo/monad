// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const NS = "http://www.w3.org/2000/svg";
export const el = (tag, at = {}, parent) => {
  const e = document.createElementNS(NS, tag);
  for (const [k, v] of Object.entries(at)) e.setAttribute(k, v);
  parent?.append(e);
  return e;
};
export const up = (runs) =>
  [
    ...runs,
  ].sort((a, b) => a - b);
export const groupsOf = (id) => {
  const g = window.DATA.cases[id].groups;
  return g.length > 1
    ? [
        g[1],
        g[0],
      ]
    : g;
};
export const topOf = (id) => Math.max(...groupsOf(id).flatMap((g) => g.runs));
export const plate = (host, id, { w, h, axis = "x" }) => {
  const s = el("svg", {
    "aria-label": window.DATA.cases[id].measure,
    "data-axis": axis,
    "data-case": id,
    "data-chart": "comparison",
    height: h,
    role: "img",
    viewBox: `0 0 ${w} ${h}`,
    width: w,
  });
  host.append(s);
  return s;
};
export const mark = (s, g, v, at, anchor = "center") =>
  el(
    "rect",
    {
      ...at,
      class: "run",
      "data-anchor": anchor,
      "data-group": g.name,
      "data-run": v,
    },
    s,
  );
export const zeroAt = (s, x, y, w, h) =>
  el(
    "rect",
    {
      class: "zero",
      "data-zero": "",
      height: h,
      width: w,
      x,
      y,
    },
    s,
  );
export const sheet = (host, versions, cases, size) => {
  for (const v of versions) {
    const row = document.createElement("section");
    row.className = "version";
    row.innerHTML = `<h2>${v.n}</h2><p>${v.name}</p>`;
    const cells = document.createElement("div");
    cells.className = "cells";
    for (const id of cases) {
      const f = document.createElement("figure");
      cells.append(f);
      v.draw(f, id, size);
    }
    row.append(cells);
    host.append(row);
  }
};
