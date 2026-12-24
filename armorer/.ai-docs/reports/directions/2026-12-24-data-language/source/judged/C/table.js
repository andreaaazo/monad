// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { decimalsOf, el, print, run, sorted, tail } from "./figure.js";

const middle = (group) => sorted(group.runs)[1];
const ratio = (row) => middle(row.groups[1]) / middle(row.groups[0]);
const all = window.DATA.table.map((row, i) => ({
  ...row,
  id: `row${i + 1}`,
}));
const places = all.flatMap((row) =>
  row.groups.flatMap((group) =>
    group.runs.map((value) => [
      value / middle(row.groups[0]),
      print(value, decimalsOf(row)),
    ]),
  ),
);
const [far, widest] = places.reduce((a, b) => (b[0] > a[0] ? b : a));
const lines = (row) => {
  const base = middle(row.groups[0]) * far;
  const decimals = decimalsOf(row);
  const body = el("tbody", {
    class: "row",
    "data-axis": "x",
    "data-case": row.id,
    "data-chart": "row",
    role: "rowgroup",
  });
  row.groups.forEach((group, i) => {
    const [first] = sorted(group.runs);
    const text = print(first, decimals);
    const share = first / base;
    body.append(
      el(
        "tr",
        {
          role: "row",
        },
        i === 0
          ? el(
              "th",
              {
                class: "what",
                role: "rowheader",
                rowspan: 2,
                scope: "rowgroup",
              },
              `${row.measure} `,
              el("span", {}, row.unit),
            )
          : null,
        i === 0
          ? el(
              "td",
              {
                class: "change",
                role: "cell",
                rowspan: 2,
              },
              row.holds ? row.change : "not clear",
            )
          : null,
        el(
          "th",
          {
            class: "who",
            "data-side": share > 0.6 ? "left" : "right",
            role: "rowheader",
            scope: "row",
            style: `--share:${share.toFixed(6)};--own:${text.replace(".", "").length};--dot:${decimals ? 1 : 0}`,
          },
          group.name,
        ),
        el(
          "td",
          {
            class: "drawn",
            "data-anchor": "left",
            "data-zero": i === 0 ? "" : null,
            role: "cell",
          },
          ...sorted(group.runs).map((value) =>
            run(value, group.name, value / base, decimals),
          ),
        ),
      ),
    );
  });
  return body;
};
const head = (text) =>
  el(
    "th",
    {
      role: "columnheader",
      scope: "col",
    },
    text,
  );
export const table = (ids = all.map((row) => row.id), parted = true) => {
  const node = el(
    "table",
    {
      class: "sheet",
      role: "table",
      style: tail(widest),
    },
    el(
      "thead",
      {
        role: "rowgroup",
      },
      el(
        "tr",
        {
          role: "row",
        },
        head("Measure"),
        head("Difference"),
        head("Layout"),
        head("3 runs, from zero"),
      ),
    ),
  );
  const rows = ids.map((id) => all.find((row) => row.id === id));
  if (!parted) {
    node.append(...rows.map(lines));
    return node;
  }
  for (const [better, title, side] of [
    [
      "more",
      "More is better",
      "further right",
    ],
    [
      "less",
      "Less is better",
      "further left",
    ],
  ]) {
    const mine = rows.filter((row) => row.better === better);
    mine.sort((a, b) =>
      better === "more" ? ratio(b) - ratio(a) : ratio(a) - ratio(b),
    );
    node.append(
      el(
        "tbody",
        {
          class: "part",
          role: "rowgroup",
        },
        el(
          "tr",
          {
            role: "row",
          },
          el(
            "th",
            {
              colspan: 4,
              role: "rowheader",
              scope: "rowgroup",
            },
            `${title}: `,
            el("span", {}, side),
          ),
        ),
      ),
      ...mine.map(lines),
    );
  }
  return node;
};
document.querySelector("[data-table]")?.append(table());
