// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { bearing, decimalsOf, el, print, sorted, tail } from "./figure.js";

const middle = (group) => sorted(group.runs)[1];
const ratio = (row) => middle(row.groups[1]) / middle(row.groups[0]);
const all = window.DATA.table;
const far = Math.max(...all.map(ratio));
const head = (text, colspan) =>
  el(
    "th",
    {
      colspan,
      scope: "col",
    },
    text,
  );
const table = el(
  "table",
  {
    class: "rest",
    style: tail("1530"),
  },
  el(
    "caption",
    {},
    "Desktop, NVMe ",
    el(
      "span",
      {},
      "disko default above, monados below. A disc marks what holds.",
    ),
  ),
  el(
    "thead",
    {},
    el(
      "tr",
      {},
      head("Measure"),
      head("Difference"),
      head("Middle run, from zero"),
      head("The other two"),
    ),
  ),
);
for (const [better, title] of [
  [
    "more",
    "More is better",
  ],
  [
    "less",
    "Less is better",
  ],
]) {
  table.append(
    el(
      "tbody",
      {
        class: "part",
      },
      el(
        "tr",
        {},
        el(
          "th",
          {
            colspan: 4,
            scope: "rowgroup",
          },
          title,
        ),
      ),
    ),
  );
  const rows = all
    .filter((row) => row.better === better)
    .sort((a, b) =>
      better === "more" ? ratio(b) - ratio(a) : ratio(a) - ratio(b),
    );
  for (const row of rows) {
    const body = el("tbody", {
      class: "row",
    });
    const base = middle(row.groups[0]) * far;
    const decimals = decimalsOf(row);
    row.groups.forEach((group, i) => {
      const runs = sorted(group.runs).map((value) => print(value, decimals));
      const share = middle(group) / base;
      body.append(
        el(
          "tr",
          {
            "aria-label": group.name,
          },
          i === 0
            ? el(
                "th",
                {
                  rowspan: 2,
                  scope: "rowgroup",
                },
                row.measure,
                el("span", {}, row.unit),
              )
            : null,
          i === 0
            ? el(
                "td",
                {
                  rowspan: 2,
                },
                row.holds ? row.change : "not clear",
              )
            : null,
          el(
            "td",
            {
              class: "set",
              style: `--share:${share.toFixed(6)};--bearing:${bearing(runs[1])}em`,
            },
            row.holds && i === 1
              ? el("i", {
                  class: "holds",
                })
              : null,
            el(
              "span",
              {
                class: "run",
              },
              runs[1],
            ),
          ),
          el(
            "td",
            {
              class: "range",
            },
            `${runs[0]} and ${runs[2]}`,
          ),
        ),
      );
    });
    table.append(body);
  }
}
document.querySelector("main").append(table);
