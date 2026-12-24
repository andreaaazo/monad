// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import fs from "node:fs";

const [, , dataFile, fontFile, outFile] = process.argv;
const font = fs.readFileSync(fontFile).toString("base64");
const { systems, own } = JSON.parse(fs.readFileSync(dataFile, "utf8"));
const LINE = 28,
  MAX = 132,
  K = 8.5,
  LEFT = 236,
  TOP = 176,
  ROW = 38,
  GAP = 26;
const x = (v) => LEFT + Math.round(v * K);
const rows = [
  ...systems,
  own,
];
const y = (i) => TOP + i * ROW + (i === systems.length ? GAP : 0);
const bottom = y(rows.length - 1) + ROW;
const mark = (v, cy) =>
  v % LINE === 0
    ? `<circle cx="${x(v)}" cy="${cy}" r="7"/>`
    : v % (LINE / 4) === 0
      ? `<circle cx="${x(v)}" cy="${cy}" r="6" class="part"/>`
      : `<rect x="${x(v) - 1}" y="${cy - 8}" width="3" height="16"/>`;
const guides = [
  28,
  56,
  84,
  112,
]
  .map(
    (v) =>
      `<line x1="${x(v) + 0.5}" x2="${x(v) + 0.5}" y1="${TOP - 24}" y2="${bottom}" class="rule"/><text x="${x(v)}" y="${TOP - 34}" text-anchor="middle">${v}</text>`,
  )
  .join("");
const body = rows
  .map((s, i) => {
    const cy = y(i) + ROW / 2 - 8;
    return `<text x="${LEFT - 24}" y="${cy + 6}" text-anchor="end"${i === systems.length ? ' class="own"' : ""}>${s.name}</text><g>${s.space
      .filter((v) => v <= MAX)
      .map((v) => mark(v, cy))
      .join("")}</g>`;
  })
  .join("");
fs.writeFileSync(
  outFile,
  `<!doctype html><html lang="en"><meta charset="utf-8"><title>Space scales against a line of 28 px</title><style>
@font-face{font-family:Barlow;font-weight:500;src:url(data:font/woff2;base64,${font})}
body{margin:0;background:#F3F1F4;font:400 18px/28px Inter,sans-serif;color:#15161C}
svg{display:block}text{font:400 18px/28px Inter,sans-serif;fill:#15161C}.title{font:500 30px/36px Barlow,sans-serif;fill:#41414C}
.own{font-weight:600}.rule{stroke:#7883B2;stroke-width:1}rect,circle{fill:#15161C}.part{fill:#F3F1F4;stroke:#15161C;stroke-width:2}
</style><svg width="1440" height="${bottom + 84}" role="img" aria-label="Space scales of 15 systems against multiples of 28 px">
<text x="40" y="58" class="title">28 px is a step of two of these fifteen scales</text>
<text x="40" y="96">One mark for each step of the default scale, up to 132 px at 100%. The blue rules stand at 1, 2, 3 and 4 lines of 28 px.</text>
${guides}${body}
<g transform="translate(40 ${bottom + 34})"><circle cx="8" cy="0" r="7"/><text x="26" y="6">whole lines of 28</text><circle cx="222" cy="0" r="6" class="part"/><text x="240" y="6">quarters of the line: 7, 14, 42, 70</text><rect x="566" y="-8" width="3" height="16"/><text x="582" y="6">any other step</text></g>
</svg></html>`,
);
console.log(bottom + 84);
