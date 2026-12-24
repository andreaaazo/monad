// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { comparison, DATA } from "./lines.js";

const ORDER = [
  [
    8,
    2,
    3,
    5,
    4,
    10,
    9,
  ],
  [
    13,
    14,
  ],
  [
    15,
  ],
  [
    12,
    11,
  ],
  [
    1,
  ],
  [
    7,
  ],
  [
    6,
  ],
];
const range = (g) =>
  g.runs.every((r) => r === g.runs[0]) ? "all equal" : `${g.low} to ${g.high}`;
const count = (r) => r.groups.every((g) => g.runs.every(Number.isInteger));
const verdict = (r, words) => {
  if (!r.holds) return "<b>not clear</b>";
  if (!words) return `<b>${r.change}</b>`;
  const more = r.change.startsWith("+") === (r.better === "more");
  return `<b>${r.change}, ${more ? "better" : "worse"}</b>`;
};
export const rows = ({ ranges = true, words = true } = {}) =>
  ORDER.map(
    (group) =>
      `<tbody>${group
        .map((n, i) => {
          const r = DATA.table[n - 1],
            [a, b] = r.groups,
            cells = (g) =>
              `<td class="median"><span class="who">${g.name}</span>${count(r) ? Math.round(g.median) : g.median}</td>${ranges ? `<td class="range">${range(g)}</td>` : ""}`;
          return `<tr>${i ? "" : `<th class="unit-head" scope="rowgroup" rowspan="${group.length}">${r.unit}, ${r.better}<span class="who"> is better</span></th>`}<th class="measure" scope="row">${r.measure}</th>${cells(a)}${cells(b)}<td class="drawn">${comparison(
            r,
            `row${n}`,
            {
              dot: false,
              kind: "row",
              names: false,
              say: r.holds ? `${r.change}.` : "Not clear.",
              scale: false,
              values: false,
            },
          )}</td><td class="verdict">${verdict(r, words)}</td></tr>`;
        })
        .join("")}</tbody>`,
  ).join("");
export const roles = (table) => {
  const set = (q, role) => {
    for (const e of table.querySelectorAll(q)) e.setAttribute("role", role);
  };
  table.setAttribute("role", "table");
  set("thead, tbody", "rowgroup");
  set("tr", "row");
  set("thead th", "columnheader");
  set("tbody th", "rowheader");
  set("td", "cell");
};
