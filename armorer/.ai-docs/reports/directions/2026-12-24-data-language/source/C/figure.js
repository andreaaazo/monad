// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const BEARING = {
  0: 0.0512,
  1: 0.0953,
  2: 0.0724,
  3: 0.054,
  4: 0.0381,
  5: 0.0643,
  6: 0.0541,
  7: 0.0757,
  8: 0.0541,
  9: 0.0541,
};
export const print = (value, decimals = 0) => {
  const whole = value * 10 ** decimals;
  const floor = Math.floor(whole);
  const half = Math.abs(whole - floor - 0.5) < 1e-6;
  const rounded = half ? floor + (floor % 2) : Math.round(whole);
  return (rounded / 10 ** decimals).toFixed(decimals);
};
export const decimalsOf = (measure) => {
  const shown = measure.groups[0].median ?? "0";
  const point = shown.indexOf(".");
  return point < 0 ? 0 : shown.length - point - 1;
};
export const bearing = (text) => BEARING[text[0]];
export const tail = (text) =>
  `--digits:${text.replace(".", "").length};--points:${text.includes(".") ? 1 : 0};--first:${bearing(text)}em`;
export const sorted = (runs) =>
  [
    ...runs,
  ].sort((a, b) => a - b);
export const el = (tag, attributes = {}, ...children) => {
  const node = document.createElement(tag);
  for (const [key, value] of Object.entries(attributes))
    if (value !== null && value !== undefined) node.setAttribute(key, value);
  node.append(...children.filter((child) => child !== null));
  return node;
};
export const run = (value, group, share, decimals = 0) => {
  const text = print(value, decimals);
  return el(
    "span",
    {
      class: "run",
      "data-anchor": "left",
      "data-group": group,
      "data-ink": "text",
      "data-run": value,
      style: `--share:${share.toFixed(6)};--bearing:${bearing(text)}em`,
    },
    text,
  );
};
export const top = (measure) =>
  Math.max(...measure.groups.flatMap((group) => group.runs));
export const chart = (
  measure,
  {
    how,
    id,
    kind = "comparison",
    label,
    max = top(measure),
    mark = null,
    zero = `0 ${measure.unit}, ${measure.better} is better`,
  },
) => {
  const decimals = decimalsOf(measure);
  const table = el("table", {
    "aria-label": label,
    class: "runs",
    "data-axis": "x",
    "data-case": id,
    "data-chart": kind,
    "data-many": measure.groups.some((group) => group.runs.length > 10)
      ? ""
      : null,
    role: "table",
    style: tail(print(max, decimals)),
  });
  table.append(
    el(
      "tbody",
      {
        class: "zero",
        role: "rowgroup",
      },
      el(
        "tr",
        {
          role: "row",
        },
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
            how ? `${zero}. ${how}` : zero,
          ),
        ),
      ),
    ),
  );
  for (const group of measure.groups) {
    const body = el("tbody", {
      class: "group",
      role: "rowgroup",
    });
    const runs = sorted(group.runs);
    runs.forEach((value, i) => {
      const cell = el(
        "td",
        {
          role: "cell",
        },
        run(value, group.name, value / max, decimals),
      );
      if (mark === group.name && i === (runs.length - 1) / 2)
        cell.firstChild.before(
          el("i", {
            class: "node",
            style: cell.firstChild.getAttribute("style"),
          }),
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
  return table;
};
