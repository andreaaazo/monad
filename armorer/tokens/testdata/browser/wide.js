// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

const place = (part) => {
  const { left, top, width } = part.getBoundingClientRect();
  return [
    left,
    top,
    width,
  ];
};

const widen = (table, columns) => {
  for (const row of table.rows) {
    while (row.cells.length < columns) {
      row.append(row.cells[1].cloneNode(true));
    }
  }
  for (const head of Array.from(table.rows[0].cells).slice(2)) {
    head.textContent = "Highest";
  }
};

const box = (table, rule) => {
  const style = document.createElement("style");
  style.textContent = rule;
  document.head.append(style);
  const outer = document.createElement("div");
  outer.className = "wide-table";
  table.before(outer);
  outer.append(document.createElement("div"));
  outer.firstElementChild.append(table);
};

globalThis.readWideTable = ({ columns, rule }) => {
  const table = document.querySelector("table");
  widen(table, columns);
  const bare = place(table);
  box(table, rule);
  const boxed = place(table);
  const { clientWidth, scrollWidth } = document.documentElement;
  const heading = document.createElement("h2");
  heading.textContent = "Each system";
  table.before(heading);
  const inset = Number.parseFloat(getComputedStyle(document.body).paddingLeft);
  return {
    bare,
    boxed,
    heading: place(heading)[0],
    line: place(document.querySelector(".result").lastElementChild)[0],
    margin: place(document.body)[0] + inset,
    over: scrollWidth - clientWidth,
  };
};
