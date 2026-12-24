// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";
import { svg } from "./build.mjs";

const faces = [
  [
    "Inter",
    500,
    18,
    28,
  ],
  [
    "Inter",
    400,
    18,
    28,
  ],
  [
    "Inter",
    500,
    16,
    25,
  ],
  [
    "Inter",
    500,
    36,
    56,
  ],
  [
    "JetBrains Mono",
    400,
    18,
    28,
  ],
  [
    "Literata",
    400,
    24,
    36,
  ],
  [
    "Barlow",
    500,
    24,
    28,
  ],
];
const at = "calc((1cap - 1em) / 2)";
const ways = {
  "1 cap alone": at,
  "2 cap, to the nearest pixel": `round(${at}, 1px)`,
  "3 cap, rounded up": `round(up, ${at}, 1px)`,
  "4 cap, rounded down": `round(down, ${at}, 1px)`,
  "5 by hand, -0.125em": "-0.125em",
};
const shifts = [
  0,
  0.25,
  0.5,
  0.75,
];
const cells = [];
let html = "";
faces.forEach(([f, w, s, l], row) => {
  Object.entries(ways).forEach(([way, v], a) =>
    shifts.forEach((shift, b) => {
      const x = (a * 4 + b) * 110;
      const y = row * 80;
      cells.push({
        face: `${f} ${w}, ${s}/${l}`,
        shift,
        way,
        x,
        y,
      });
      html += `<div style="left:${x}px;top:${y + 10 + shift}px;font:${w} ${s}px/${l}px '${f}'">${svg("success").replace("<svg ", `<svg style="vertical-align:${v}" `)}<b style="font-weight:inherit;margin-left:8px">H</b></div>`;
    }),
  );
});
writeFileSync(
  "out/middle.html",
  `<!doctype html><!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi --><!-- SPDX-License-Identifier: AGPL-3.0-or-later --><html lang="en"><meta charset="utf-8"><title>Middle</title><link rel="stylesheet" href="../src/fonts.css"><link rel="stylesheet" href="../src/icon.css"><style>body{margin:0}div{position:absolute;column-gap:8px;white-space:nowrap;color:#000}</style>${html}</html>`,
);
writeFileSync("out/middle.json", JSON.stringify(cells));
