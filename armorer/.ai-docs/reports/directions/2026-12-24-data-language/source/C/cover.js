// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { el, run, sorted, tail, top } from "./figure.js";

const measure = window.DATA.cases["1"];
const max = top(measure);
const table = el("table", {
  "aria-label": `monados reads a large file at three times the speed. 1291 against 395 ${measure.unit}, 3 runs each, in order of value`,
  class: "runs",
  "data-axis": "x",
  "data-case": "1",
  "data-chart": "comparison",
  role: "table",
  style: tail(String(max)),
});
for (const group of measure.groups) {
  const body = el("tbody", {
    class: "group",
    "data-anchor": "left",
    "data-zero": "",
    role: "rowgroup",
  });
  sorted(group.runs).forEach((value, i) => {
    const mark = run(value, group.name, value / max);
    const cell = el("td", {
      role: "cell",
    });
    if (i === 1 && group.name === "monados")
      cell.append(
        el("i", {
          class: "node",
          style: mark.getAttribute("style"),
        }),
      );
    cell.append(mark);
    if (i === 1 && group.name !== "monados")
      cell.append(
        el(
          "span",
          {
            class: "unit-word",
          },
          measure.unit,
        ),
      );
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
                role: "rowheader",
                scope: "rowgroup",
                style: mark.getAttribute("style"),
              },
              group.name,
            )
          : null,
        cell,
      ),
    );
  });
  table.append(body);
}
document.querySelector("figure").append(
  el(
    "p",
    {
      class: "from",
    },
    "0",
  ),
  table,
);
