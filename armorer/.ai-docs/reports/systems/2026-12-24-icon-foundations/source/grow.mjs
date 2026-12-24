// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";
import { svg } from "./build.mjs";

const at = "round((1cap - 1em) / 2, 1px)";
const cells = [];
let html = "";
[
  [
    "Inter",
    400,
  ],
  [
    "Inter",
    500,
  ],
].forEach(([f, w], r) => {
  for (let k = 16; k <= 40; k++)
    [
      0,
      0.5,
    ].forEach((shift, b) => {
      const x = (k - 16) * 86;
      const y = (r * 2 + b) * 90;
      cells.push({
        face: `${f} ${w}`,
        shift,
        way: k,
        x,
        y,
      });
      html += `<div style="left:${x}px;top:${y + 10 + shift}px;font:${w} ${k}px/${1.5556} '${f}'">${svg("success").replace("<svg ", `<svg style="vertical-align:${at}" `)}<b style="font-weight:inherit;margin-left:8px">H</b></div>`;
    });
});
writeFileSync(
  "out/grow.html",
  `<!doctype html><!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi --><!-- SPDX-License-Identifier: AGPL-3.0-or-later --><html lang="en"><meta charset="utf-8"><title>Growing text</title><link rel="stylesheet" href="../src/fonts.css"><link rel="stylesheet" href="../src/icon.css"><style>body{margin:0}div{position:absolute;column-gap:8px;white-space:nowrap;color:#000}.icon{margin-right:6px}</style>${html}</html>`,
);
writeFileSync("out/grow.json", JSON.stringify(cells));
