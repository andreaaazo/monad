// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";
import { body, box, page } from "./build.mjs";

const leading = {
  16: 25,
  18: 28,
  36: 56,
};
const shifts = [
  0,
  0.25,
  0.5,
  0.75,
];
const pair = `${box("error", "before")}<b>H</b>`;
const inside = (style, html = pair) => `<div style="${style}">${html}</div>`;
const flex = (align) => `display:flex;align-items:${align}`;
const bare = `<svg style="inline-size:1em;block-size:1em;margin-inline-end:.4444em;vertical-align:round((1cap - 1em) / 2, 1px)" viewBox="0 0 16 16" fill="none">${body("error")}</svg><b>H</b>`;
const places = {
  "a cell": `<table><tr><td style="padding:0">${pair}</td></tr></table>`,
  "a flexible button": `<button style="all:unset;display:inline-flex;align-items:center">${pair}</button>`,
  "a flexible row, centred": inside(flex("center")),
  "a flexible row, on the baseline": inside(flex("baseline")),
  "a flexible row, stretched": inside(flex("stretch")),
  "a grid": inside(
    "display:grid;grid-template-columns:auto 1fr;align-items:baseline",
  ),
  "a line of text": inside(""),
  "the first line of a block": `<div class="icon-hang">${pair}</div>`,
};
const wrong = {
  "FAULT by hand, -0.125 em": `<div class="hand">${pair}</div>`,
  "FAULT no box, centred": inside(flex("center"), bare),
  "FAULT no box, on the baseline": inside(flex("baseline"), bare),
  "FAULT not rounded": `<div class="exact">${pair}</div>`,
};
const cells = [];
let html = "";
Object.entries({
  ...places,
  ...wrong,
}).forEach(([place, inner], row) => {
  Object.entries(leading).forEach(([size, line], column) =>
    shifts.forEach((shift, k) => {
      const x = (column * 4 + k) * 110;
      const y = row * 80;
      cells.push({
        place,
        shift,
        size: Number(size),
        x,
        y,
      });
      html += `<div class="m" style="left:${x}px;top:${y + 10 + shift}px;font:500 ${size}px/${line}px Inter">${inner}</div>`;
    }),
  );
});
page(
  "pixels",
  "html,body{background:#fff;padding:0}.m{position:absolute;color:#000;white-space:nowrap}.m b{font-weight:inherit}.m tr{border:0}.exact svg{vertical-align:calc((1cap - 1em) / 2)}.hand svg{vertical-align:-.125em}",
  html,
);
writeFileSync("out/pixels.json", JSON.stringify(cells));
