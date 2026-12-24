// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { el, print, run, tail } from "./figure.js";
export const trend = (
  { results, series, unit, measure },
  count = results.length,
) => {
  const shown = results.slice(0, count);
  const max = Math.max(
    ...results.flatMap((result) => series.map((name) => result[name])),
  );
  const say = (date, year) =>
    new Date(`${date}T00:00Z`).toLocaleDateString("en-GB", {
      day: "numeric",
      month: "long",
      timeZone: "UTC",
      year: year ? "numeric" : undefined,
    });
  return series.map((name) => {
    const table = el("table", {
      "aria-label": `${name}. ${measure}, in ${unit}, ${shown.length} results in order of date`,
      class: "line",
      "data-axis": "x",
      "data-case": `trend-${name}`,
      "data-chart": "trend",
      role: "table",
      style: tail(print(max)),
    });
    table.append(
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
          el(
            "th",
            {
              class: "date",
              role: "columnheader",
              scope: "col",
            },
            el("span", {}, "Date"),
          ),
          el(
            "th",
            {
              class: "series",
              role: "columnheader",
              scope: "col",
              style: `--share:${(Math.min(...shown.map((result) => result[name])) / max).toFixed(6)}`,
            },
            name,
          ),
        ),
        el(
          "tr",
          {
            role: "row",
          },
          el("td", {
            class: "date",
            role: "cell",
          }),
          el(
            "td",
            {
              role: "cell",
            },
            el(
              "span",
              {
                class: "nought",
                "data-anchor": "left",
                "data-zero": "",
              },
              `0 ${unit}`,
            ),
          ),
        ),
      ),
    );
    const body = el("tbody", {
      role: "rowgroup",
    });
    shown.forEach((result, i) => {
      const fresh = i === 0 || result.date !== shown[i - 1].date;
      body.append(
        el(
          "tr",
          {
            "data-fresh": fresh ? "" : null,
            role: "row",
          },
          el(
            "th",
            {
              class: "date",
              role: "rowheader",
              scope: "row",
            },
            el("span", {}, say(result.date, i === 0)),
          ),
          el(
            "td",
            {
              role: "cell",
            },
            run(result[name], name, result[name] / max),
          ),
        ),
      );
    });
    table.append(body);
    return table;
  });
};
const figure = document.querySelector("main > figure");
if (figure) figure.append(...trend(window.DATA.trend));
